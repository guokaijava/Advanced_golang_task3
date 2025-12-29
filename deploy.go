package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/blocto/solana-go-sdk/client"
	"github.com/blocto/solana-go-sdk/common"
	"github.com/blocto/solana-go-sdk/program/system"
	"github.com/blocto/solana-go-sdk/rpc"
	"github.com/blocto/solana-go-sdk/types"
)

// 分块部署程序（解决 Request body too large 问题）
func DeployProgramWithChunks(ctx context.Context, rpcEndpoint string, deployerPrivateKey []byte, programFilePath string) (string, error) {
	// 1. 初始化
	c := client.NewClient(rpcEndpoint)

	// 2. 加载部署者
	deployer, err := types.AccountFromBytes(deployerPrivateKey)
	if err != nil {
		return "", fmt.Errorf("加载部署者钱包失败: %v", err)
	}

	// 3. 读取程序文件
	programData, err := os.ReadFile(programFilePath)
	if err != nil {
		return "", fmt.Errorf("读取程序文件失败: %v", err)
	}

	fmt.Printf("📦 程序文件: %s (%d 字节)\n", programFilePath, len(programData))
	fmt.Printf("👤 部署者: %s\n", deployer.PublicKey.ToBase58())

	// 4. 创建程序账户
	programAccount := types.NewAccount()
	fmt.Printf("🔑 生成程序账户: %s\n", programAccount.PublicKey.ToBase58())

	// 5. 计算租金
	rentExemption, err := c.GetMinimumBalanceForRentExemption(ctx, uint64(len(programData)))
	if err != nil {
		return "", fmt.Errorf("计算租金失败: %v", err)
	}

	fmt.Printf("💰 所需租金: %d lamports (约 %.4f SOL)\n",
		rentExemption, float64(rentExemption)/1e9)

	// 6. 第一步：创建程序账户
	fmt.Println("\n=== 步骤1: 创建程序账户 ===")
	programID, err := createProgramAccount(ctx, c, deployer, programAccount, rentExemption, len(programData))
	if err != nil {
		return "", fmt.Errorf("创建程序账户失败: %v", err)
	}

	// 7. 第二步：分块写入程序数据
	fmt.Println("\n=== 步骤2: 写入程序数据 ===")
	err = writeProgramDataInChunks(ctx, c, deployer, programID, programData, programAccount)
	if err != nil {
		return "", fmt.Errorf("写入程序数据失败: %v", err)
	}

	// 8. 第三步：最终化程序
	fmt.Println("\n=== 步骤3: 最终化程序 ===")
	err = finalizeProgram(ctx, c, deployer, programID)
	if err != nil {
		return "", fmt.Errorf("最终化程序失败: %v", err)
	}

	fmt.Println("\n🎉 所有步骤完成!")
	return programID, nil
}

// 步骤1: 创建程序账户
func createProgramAccount(ctx context.Context, c *client.Client,
	deployer, programAccount types.Account, lamports uint64, space int) (string, error) {

	fmt.Println("创建程序账户...")

	recentBlockhash, err := c.GetLatestBlockhash(ctx)
	if err != nil {
		return "", err
	}

	// 创建账户指令
	createAccountInstruction := system.CreateAccount(system.CreateAccountParam{
		From:     deployer.PublicKey,
		New:      programAccount.PublicKey,
		Owner:    common.BPFLoaderUpgradeableProgramID,
		Lamports: lamports,
		Space:    uint64(space),
	})

	// 创建交易
	tx, err := types.NewTransaction(types.NewTransactionParam{
		Message: types.NewMessage(types.NewMessageParam{
			FeePayer:        deployer.PublicKey,
			RecentBlockhash: recentBlockhash.Blockhash,
			Instructions:    []types.Instruction{createAccountInstruction},
		}),
		Signers: []types.Account{deployer, programAccount},
	})
	if err != nil {
		return "", err
	}

	// 发送交易
	signature, err := c.SendTransaction(ctx, tx)
	if err != nil {
		return "", err
	}

	fmt.Printf("✅ 创建账户交易: %s\n", signature)

	// 等待确认
	if err := waitForConfirmation(ctx, c, signature, 30); err != nil {
		return "", err
	}

	return programAccount.PublicKey.ToBase58(), nil
}

// 步骤2: 分块写入程序数据
func writeProgramDataInChunks(ctx context.Context, c *client.Client,
	deployer types.Account, programID string, programData []byte, programAccount types.Account) error {

	programPubkey := common.PublicKeyFromString(programID)

	// RPC 限制：每个交易大约 64KB
	// 每个 Write 指令头部 12 字节，所以每块数据要小于 16KB
	chunkSize := 900 // 留出头部空间

	totalChunks := (len(programData) + chunkSize - 1) / chunkSize
	fmt.Printf("程序数据需要分成 %d 块 (每块最大 %d 字节)\n", totalChunks, chunkSize)

	for chunkIndex := 0; chunkIndex < totalChunks; chunkIndex++ {
		offset := chunkIndex * chunkSize
		end := offset + chunkSize
		if end > len(programData) {
			end = len(programData)
		}

		chunk := programData[offset:end]

		fmt.Printf("写入块 %d/%d (字节 %d-%d, 大小 %d)\n",
			chunkIndex+1, totalChunks, offset, end, len(chunk))

		// 创建 Write 指令
		writeInstruction := createWriteInstruction(deployer.PublicKey, programPubkey, uint32(offset), chunk)

		// 发送交易
		recentBlockhash, err := c.GetLatestBlockhash(ctx)
		if err != nil {
			return err
		}

		tx, err := types.NewTransaction(types.NewTransactionParam{
			Message: types.NewMessage(types.NewMessageParam{
				FeePayer:        deployer.PublicKey,
				RecentBlockhash: recentBlockhash.Blockhash,
				Instructions:    []types.Instruction{writeInstruction},
			}),
			Signers: []types.Account{deployer},
		})
		if err != nil {
			return err
		}

		// 先模拟交易
		// if chunkIndex == 0 {
		// 	fmt.Println("模拟第一块交易...")
		// 	simulateResponse, err := c.SimulateTransaction(ctx, tx)
		// 	if err != nil {
		// 		return fmt.Errorf("模拟交易失败: %v", err)
		// 	}

		// 	if simulateResponse.Err != nil {
		// 		return fmt.Errorf("模拟交易错误: %v", simulateResponse.Err)
		// 	}
		// 	fmt.Println("✅ 模拟成功")
		// }

		// 发送交易
		signature, err := c.SendTransaction(ctx, tx)
		if err != nil {
			return fmt.Errorf("发送 Write 交易失败: %v", err)
		}

		fmt.Printf("  交易签名: %s\n", signature)

		// 等待确认（可以适当减少等待时间）
		if err := waitForConfirmation(ctx, c, signature, 30); err != nil {
			return err
		}

		// 避免发送太快
		time.Sleep(500 * time.Millisecond)
	}

	fmt.Println("✅ 所有数据块写入完成")
	return nil
}

// 创建 Write 指令
func createWriteInstruction(deployer common.PublicKey, programAccount common.PublicKey, offset uint32, data []byte) types.Instruction {
	// Write 指令格式: [2][offset: u32][data_length: u32][data...]
	instructionData := make([]byte, 12+len(data))

	// 指令ID = 2 (Write)
	binary.LittleEndian.PutUint32(instructionData[0:4], 2)

	// offset
	binary.LittleEndian.PutUint32(instructionData[4:8], offset)

	// data length
	binary.LittleEndian.PutUint32(instructionData[8:12], uint32(len(data)))

	// 数据
	copy(instructionData[12:], data)

	return types.Instruction{
		ProgramID: common.BPFLoaderUpgradeableProgramID,
		Accounts: []types.AccountMeta{
			{PubKey: programAccount, IsSigner: false, IsWritable: true},
			{PubKey: deployer, IsSigner: true, IsWritable: false},
			{PubKey: common.SystemProgramID, IsSigner: false, IsWritable: false},
		},
		Data: instructionData,
	}
}

// 步骤3: 最终化程序
func finalizeProgram(ctx context.Context, c *client.Client,
	deployer types.Account, programID string) error {

	fmt.Println("最终化程序...")

	programPubkey := common.PublicKeyFromString(programID)

	// Finalize 指令数据: [3]
	finalizeData := make([]byte, 4)
	binary.LittleEndian.PutUint32(finalizeData, 3) // Finalize = 3

	finalizeInstruction := types.Instruction{
		ProgramID: common.BPFLoaderUpgradeableProgramID,
		Accounts: []types.AccountMeta{
			{PubKey: programPubkey, IsSigner: false, IsWritable: true},
		},
		Data: finalizeData,
	}

	recentBlockhash, err := c.GetLatestBlockhash(ctx)
	if err != nil {
		return err
	}

	tx, err := types.NewTransaction(types.NewTransactionParam{
		Message: types.NewMessage(types.NewMessageParam{
			FeePayer:        deployer.PublicKey,
			RecentBlockhash: recentBlockhash.Blockhash,
			Instructions:    []types.Instruction{finalizeInstruction},
		}),
		Signers: []types.Account{deployer},
	})
	if err != nil {
		return err
	}

	signature, err := c.SendTransaction(ctx, tx)
	if err != nil {
		return err
	}

	fmt.Printf("✅ 最终化交易: %s\n", signature)

	return waitForConfirmation(ctx, c, signature, 30)
}

func DeployContract1() {
	ctx := context.Background()

	// 配置
	rpcEndpoint := rpc.DevnetRPCEndpoint

	programFilePath := "./counter.so"

	// 检查文件是否存在
	if _, err := os.Stat(programFilePath); os.IsNotExist(err) {
		log.Fatalf("程序文件不存在: %s", programFilePath)
	}

	// 获取文件大小
	fileInfo, _ := os.Stat(programFilePath)
	fmt.Printf("📁 文件大小: %.2f KB\n", float64(fileInfo.Size())/1024)

	// 部署
	programID, err := DeployProgramWithChunks(ctx, rpcEndpoint, GetPrivateKey(), programFilePath)
	if err != nil {
		log.Fatal("部署失败:", err)
	}

	fmt.Printf("\n✨ 部署成功!\n")
	fmt.Printf("   程序ID: %s\n", programID)
	fmt.Printf("   网络: %s\n", rpcEndpoint)

}

package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"time"

	"github.com/blocto/solana-go-sdk/client"
	"github.com/blocto/solana-go-sdk/common"
	"github.com/blocto/solana-go-sdk/rpc"
	"github.com/blocto/solana-go-sdk/types"
)

const (
	CounterProgramId = "2sbFhKn1XERfS7Z6XEzqTVPpJ3DSfXAYWut1nQARyQwK"
	SeedPrefix       = "counter"
)

type CalculatorClient struct {
	client    *client.Client
	programID common.PublicKey
	feePayer  types.Account
}

type Counter struct {
	Discriminator [8]byte
	Authority     common.PublicKey
	Count         uint64
	Bump          uint8
}

func (c *Counter) Serialize() []byte {
	data := make([]byte, 40)
	copy(data[:32], c.Authority[:])
	binary.LittleEndian.PutUint64(data[32:40], c.Count)
	return data
}

// 获取 Counter PDA 地址
func GetCounterPDA(authority common.PublicKey, programID common.PublicKey) (common.PublicKey, uint8, error) {
	return common.FindProgramAddress(
		[][]byte{[]byte(SeedPrefix),
			authority[:]},
		programID,
	)
}

func NewCalculatorClient(rpcURL string, privateKey []byte, programID string) (*CalculatorClient, error) {
	c := client.NewClient(rpcURL)

	wallet, err := types.AccountFromBytes(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to load wallet: %v", err)
	}

	pubKey := common.PublicKeyFromString(programID)

	return &CalculatorClient{
		client:    c,
		programID: pubKey,
		feePayer:  wallet,
	}, nil
}

func LoadContract() {
	rpcEndpoint := rpc.DevnetRPCEndpoint
	ctx := context.Background()
	// 创建高级计算器客户端
	calculator, err := NewCalculatorClient(rpcEndpoint, GetPrivateKey(), CounterProgramId)

	if err != nil {
		log.Fatalf("Failed to create calculator client: %v", err)
	}

	fmt.Println("=== Solana Calculator Demo ===")

	counterPDA, bump, err := GetCounterPDA(calculator.feePayer.PublicKey, calculator.programID)
	if err != nil {
		log.Fatalf("获取PDA失败: %v", err)
	}
	fmt.Println(counterPDA, bump)
	// 1.初始化计数器
	// err = initializeCounter(ctx, calculator.client, calculator.feePayer, counterPDA, bump, calculator.programID)
	// if err != nil {
	// 	log.Fatalf("初始化失败: %v", err)
	// }
	// 2. 递增计数器
	err = incrementCounter(ctx, calculator.client, calculator.feePayer, counterPDA, bump, calculator.programID)
	if err != nil {
		log.Fatalf("递增失败: %v", err)
	}

	// 3. 查询计数器
	count, err := getCounter(ctx, calculator.client, counterPDA)
	if err != nil {
		log.Fatalf("查询失败: %v", err)
	}
	fmt.Printf("当前计数器值: %d\n", count)
}

// 查询计数器值
func getCounter(ctx context.Context, c *client.Client, counterPDA common.PublicKey) (uint64, error) {
	fmt.Println("=== 查询计数器 ===")

	accountInfo, err := c.GetAccountInfo(ctx, counterPDA.ToBase58())
	if err != nil {
		return 0, err
	}

	// if accountInfo == nil {
	// 	return 0, fmt.Errorf("账户不存在")
	// }
	fmt.Println(accountInfo)
	counter, err := DeserializeCounter(accountInfo.Data)
	if err != nil {
		return 0, err
	}

	return counter.Count, nil
}

// 反序列化 Counter
func DeserializeCounter(data []byte) (*Counter, error) {
	// 需要至少 49 字节
	if len(data) < 49 {
		return nil, fmt.Errorf("数据长度不足，需要至少49字节，实际 %d 字节", len(data))
	}

	counter := &Counter{}

	// 1. 解析 discriminator (0-7)
	copy(counter.Discriminator[:], data[0:8])

	// 2. 解析 authority (8-39)
	copy(counter.Authority[:], data[8:40])

	// 3. 解析 count (40-47)
	counter.Count = binary.LittleEndian.Uint64(data[40:48])

	// 4. 解析 bump (48)
	counter.Bump = data[48]

	return counter, nil
}

// 递增计数器
func incrementCounter(ctx context.Context, c *client.Client,
	feePayer types.Account, counterPDA common.PublicKey,
	bump uint8, programID common.PublicKey) error {

	fmt.Println("=== 递增计数器 ===")

	recentBlockhash, err := c.GetLatestBlockhash(ctx)
	if err != nil {
		return err
	}

	// Anchor 方法索引：increment 通常是 1
	instructionData := []byte{
		11,
		18,
		104,
		9,
		104,
		174,
		59,
		33,
	}

	instruction := types.Instruction{
		ProgramID: programID,
		Accounts: []types.AccountMeta{
			{PubKey: counterPDA, IsSigner: false, IsWritable: true},         // counter account
			{PubKey: feePayer.PublicKey, IsSigner: true, IsWritable: false}, // authority
		},
		Data: instructionData,
	}

	tx, err := types.NewTransaction(types.NewTransactionParam{
		Message: types.NewMessage(types.NewMessageParam{
			FeePayer:        feePayer.PublicKey,
			RecentBlockhash: recentBlockhash.Blockhash,
			Instructions:    []types.Instruction{instruction},
		}),
		Signers: []types.Account{feePayer},
	})
	if err != nil {
		return err
	}

	signature, err := sendAndConfirmTransaction(ctx, c, tx, []types.Account{feePayer})
	if err != nil {
		return err
	}

	fmt.Printf("计数器递增成功! 交易签名: %s\n", signature)

	return err
}

// 初始化计数器
func initializeCounter(ctx context.Context, c *client.Client,
	feePayer types.Account, counterPDA common.PublicKey,
	bump uint8, programID common.PublicKey) error {

	fmt.Println("=== 初始化计数器 ===")

	// 获取最近的区块哈希
	recentBlockhash, err := c.GetLatestBlockhash(ctx)
	if err != nil {
		return fmt.Errorf("获取区块哈希失败: %v", err)
	}
	// 构建初始化指令
	// instructionData := []byte{}
	// instructionData = append(instructionData, 0) // Anchor 方法索引（initialize 通常是 0）

	instructionData := []byte{
		175,
		175,
		109,
		31,
		13,
		152,
		155,
		237,
	}

	instruction := types.Instruction{
		ProgramID: programID,
		Accounts: []types.AccountMeta{
			{PubKey: counterPDA, IsSigner: false, IsWritable: true},              // counter account
			{PubKey: feePayer.PublicKey, IsSigner: true, IsWritable: true},       // authority/payer
			{PubKey: common.SystemProgramID, IsSigner: false, IsWritable: false}, // system program
		},
		Data: instructionData,
	}

	// 构建交易
	tx, err := types.NewTransaction(types.NewTransactionParam{
		Message: types.NewMessage(types.NewMessageParam{
			FeePayer:        feePayer.PublicKey,
			RecentBlockhash: recentBlockhash.Blockhash,
			Instructions:    []types.Instruction{instruction},
		}),
		Signers: []types.Account{feePayer},
	})
	if err != nil {
		return fmt.Errorf("创建交易失败: %v", err)
	}

	signature, err := sendAndConfirmTransaction(ctx, c, tx, []types.Account{feePayer})
	if err != nil {
		return err
	}

	fmt.Printf("计数器初始化成功! 交易签名: %s\n", signature)

	return nil
}

// 等待交易确认（轮询方式）
func waitForConfirmation(ctx context.Context, c *client.Client, signature string, maxRetries int) error {
	fmt.Printf("等待交易确认: %s\n", signature)

	for i := 0; i < maxRetries; i++ {
		time.Sleep(2 * time.Second) // 等待2秒

		// 获取交易状态
		txResponse, err := c.GetTransaction(ctx, signature)
		if err != nil {
			fmt.Printf("获取交易状态失败 (尝试 %d/%d): %v\n", i+1, maxRetries, err)
			continue
		}

		if txResponse != nil && txResponse.Slot > 0 {
			fmt.Printf("交易已确认! 区块: %d\n", txResponse.Slot)

			// 检查交易是否成功
			if txResponse.Meta != nil && !(txResponse.Meta.Err == nil) {
				return fmt.Errorf("交易执行失败: %v", txResponse.Meta.Err)
			}

			return nil
		}

		fmt.Printf("交易尚未确认，等待中... (尝试 %d/%d)\n", i+1, maxRetries)
	}

	return fmt.Errorf("交易确认超时")
}

// 发送并确认交易
func sendAndConfirmTransaction(ctx context.Context, c *client.Client, tx types.Transaction, signers []types.Account) (string, error) {
	// 发送交易
	signature, err := c.SendTransaction(ctx, tx)
	if err != nil {
		return "", fmt.Errorf("发送交易失败: %v", err)
	}

	fmt.Printf("交易已发送，签名: %s\n", signature)

	// 等待确认
	err = waitForConfirmation(ctx, c, signature, 30) // 最多重试30次
	if err != nil {
		return signature, fmt.Errorf("交易确认失败: %v", err)
	}

	return signature, nil
}

// 生成 Anchor discriminator
func generateDiscriminator(methodName string) []byte {
	// Anchor 使用 sha256("global:<method_name>") 的前8字节作为 discriminator
	// 简化的实现
	hash := sha256.Sum256([]byte("global:" + methodName))
	return hash[:8]
}

// 构建完整的 instruction data
func buildInstructionData(methodName string, args ...interface{}) ([]byte, error) {
	// 1. discriminator
	discriminator := generateDiscriminator(methodName)

	// 2. 参数编码
	var argsData []byte
	for _, arg := range args {
		switch v := arg.(type) {
		case uint64:
			data := make([]byte, 8)
			binary.LittleEndian.PutUint64(data, v)
			argsData = append(argsData, data...)
		case uint32:
			data := make([]byte, 4)
			binary.LittleEndian.PutUint32(data, v)
			argsData = append(argsData, data...)
		case string:
			// 字符串需要先编码长度
			length := uint32(len(v))
			lenData := make([]byte, 4)
			binary.LittleEndian.PutUint32(lenData, length)
			argsData = append(argsData, lenData...)
			argsData = append(argsData, []byte(v)...)
		case []byte:
			argsData = append(argsData, v...)
		default:
			return nil, fmt.Errorf("不支持的参数类型: %T", arg)
		}
	}

	// 3. 合并 discriminator 和参数
	result := append(discriminator, argsData...)
	return result, nil
}

// 定义 IDL 结构
type IDL struct {
	Version      string           `json:"version"`
	Name         string           `json:"name"`
	Instructions []InstructionDef `json:"instructions"`
}

type InstructionDef struct {
	Name          string       `json:"name"`
	Discriminator []int        `json:"discriminator"`
	Accounts      []AccountDef `json:"accounts"`
	Args          []ArgDef     `json:"args"`
}

type AccountDef struct {
	Name     string `json:"name"`
	IsMut    bool   `json:"isMut"`
	IsSigner bool   `json:"isSigner"`
}

type ArgDef struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// 加载 IDL 文件
func loadIDL(filename string) (*IDL, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var idl IDL
	err = json.Unmarshal(data, &idl)
	if err != nil {
		return nil, err
	}

	return &idl, nil
}

// 根据方法名获取方法索引
func getMethodIndex(idl *IDL, methodName string) ([]byte, error) {
	for _, instr := range idl.Instructions {
		if instr.Name == methodName {
			// 将 discriminator 转换为字节
			discriminator := make([]byte, len(instr.Discriminator))
			for i, v := range instr.Discriminator {
				discriminator[i] = byte(v)
			}
			return discriminator, nil
		}
	}
	return nil, fmt.Errorf("方法 %s 未找到", methodName)
}

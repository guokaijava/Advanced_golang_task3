package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	"github.com/blocto/solana-go-sdk/client"
	"github.com/blocto/solana-go-sdk/common"
	"github.com/blocto/solana-go-sdk/program/system"
	"github.com/blocto/solana-go-sdk/rpc"
	"github.com/blocto/solana-go-sdk/types"
)

func GetPrivateKey() []byte {
	homeDir, _ := os.UserHomeDir()
	keypairPath := filepath.Join(homeDir, ".config", "solana", "id.json")

	if len(os.Args) > 1 {
		keypairPath = os.Args[1]
	}

	data, err := ioutil.ReadFile(keypairPath)
	if err != nil {
		log.Fatalf("读取文件失败: %v", err)
	}

	// 2. 解析 JSON 数组
	var privateKeyBytes []byte
	if err := json.Unmarshal(data, &privateKeyBytes); err != nil {
		log.Fatalf("解析 JSON 失败: %v", err)
	}
	return privateKeyBytes
}

func SendAmount() {
	c := client.NewClient(rpc.DevnetRPCEndpoint)
	wallet, _ := types.AccountFromBytes(GetPrivateKey())

	toPubkey := common.PublicKeyFromString(os.Getenv("toAddress"))

	amount := uint64(100_000_000)

	recentBlockhashResponse, err := c.GetLatestBlockhash(context.Background())
	if err != nil {
		log.Fatalf("获取区块哈希失败: %v", err)
	}

	// 构建指令
	instruction := system.Transfer(system.TransferParam{
		From:   wallet.PublicKey,
		To:     toPubkey,
		Amount: amount,
	})

	// 创建交易
	message := types.NewMessage(
		types.NewMessageParam{
			FeePayer:        wallet.PublicKey,
			RecentBlockhash: recentBlockhashResponse.Blockhash,
			Instructions: []types.Instruction{
				instruction,
			},
		},
	)

	// 签名交易
	tx, err := types.NewTransaction(types.NewTransactionParam{
		Message: message,
		Signers: []types.Account{wallet},
	})
	if err != nil {
		log.Fatalf("创建交易失败: %v", err)
	}
	// 发送交易
	txhash, err := c.SendTransaction(context.Background(), tx)
	if err != nil {
		log.Fatalf("发送交易失败: %v", err)
	}

	fmt.Printf("转账成功! 交易哈希: %s\n", txhash)
	fmt.Printf("从: %s\n", wallet.PublicKey.ToBase58())
	fmt.Printf("到: %s\n", toPubkey.ToBase58())
	fmt.Printf("金额: %.9f SOL\n", float64(amount)/1e9)
}

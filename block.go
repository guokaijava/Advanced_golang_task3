package main

import (
	"context"
	"fmt"
	"log"

	"github.com/blocto/solana-go-sdk/client"
	"github.com/blocto/solana-go-sdk/rpc"
)

func SearchBlock() {
	client := client.NewClient(rpc.DevnetRPCEndpoint)
	ctx := context.Background()
	// 获取最新的区块高度
	slot, err := client.GetSlot(ctx)
	if err != nil {
		log.Fatal("获取最新slot失败:", err)
	}
	fmt.Printf("最新slot: %d\n", slot)
	// 获取最新区块
	recentBlock, err := client.GetBlock(ctx, slot)
	if err != nil {
		panic("查询失败: " + err.Error())
	}

	fmt.Printf("区块高度: %d\n", recentBlock.BlockHeight)
	fmt.Printf("交易数量: %d\n", len(recentBlock.Transactions))
}

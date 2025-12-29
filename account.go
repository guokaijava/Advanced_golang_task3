package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/blocto/solana-go-sdk/client"
	"github.com/blocto/solana-go-sdk/rpc"
)

func SearchAccount() {
	c := client.NewClient(rpc.DevnetRPCEndpoint)
	ctx := context.Background()

	resp, err := c.GetVersion(ctx)
	if err != nil {
		log.Fatalf("GetVersion: %v", err)
	}
	log.Println("GetVersion", resp.SolanaCore)

	address := os.Getenv("address")
	balance, err := c.GetBalance(ctx, address)
	fmt.Println(balance)

	info, err := c.GetAccountInfo(ctx, address)
	if err != nil {
		log.Fatalf("GetAccountInfo: %v", err)
	}
	log.Printf("GetAccountInfo%v", info)

	balance1, err1 := c.GetBalanceWithConfig(context.TODO(), address, client.GetBalanceConfig{
		Commitment: rpc.CommitmentFinalized,
	})
	if err1 != nil {
		log.Fatalf("GetBalanceWithConfig: %v", err1)
	}
	log.Printf("GetBalanceWithConfig %v", balance1)
}

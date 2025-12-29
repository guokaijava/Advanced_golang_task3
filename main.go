package main

import (
	"fmt"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		fmt.Println("Error loading .env file")
	}
	// 区块链查询
	//SearchBlock()
	// 账户信息
	//SearchAccount()
	// 账户转账
	// SendAmount()
	// 部署合约
	//DeployContract1()
	// 加载合约和执行方法.
	//LoadContract()
	// 监控
	//MonitorStart()
}

# Advanced_golang_task3
golang进阶打卡任务3-Salana-go实战


## 基础链交互

    // 区块链查询
	//SearchBlock()
	// 账户信息
	//SearchAccount()
	// 账户转账
	// SendAmount()
	
## 智能合约开发

    // 部署合约
	//DeployContract1()
	// 加载合约和执行方法.
	//LoadContract()
	// 监控
	//MonitorStart()

## 技术报告

1. Solana交易生命周期流程图
![alt text](flow.png)

Solana 交易生命周期的关键阶段：

准备阶段：创建、签名、序列化

传播阶段：RPC 验证、广播、进入交易池

共识阶段：打包到区块、验证者投票

执行阶段：银行处理、指令执行

确认阶段：Processed → Confirmed → Finalized

状态转换要点：

Processed：交易已被处理，但可能被重组

Confirmed：大概率安全，适合大多数应用

Finalized：绝对安全，不可逆转

失败处理：

交易可能在任何阶段失败

区块哈希过期是常见失败原因

需要适当的重试机制

2. BPF加载器工作原理图

![alt text](bpm.png)

3. 账户存储模型对比（vs EVM）

![alt text](acc2.png)

![alt text](acc1.png)
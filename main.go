package main

import (
	"DAPP-job/job"
	"DAPP-job/stor"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	// 创建一个Ethereum客户端,并打印区块信息
	client, _ := ethclient.Dial("https://sepolia.infura.io/v3/8eb9d64c61e84632b2ac3ab0d4199ef8")
	// job1测试
	/*job.QueryBlock(client, 5671744)
	// 向Sepolia账户发送Ether
	from := "0x93df6c9b947A665a0Bd7748F6B5C1601467EC516"
	job.Transfer(client, from, big.NewInt(10000000000))*/
	// job2测试
	//instance := job.DeployStor(client)
	// 合约地址：0xD2eF282af93c54D23E1214bC2BE3841d08958a75
	contractAddress := common.HexToAddress("0xD2eF282af93c54D23E1214bC2BE3841d08958a75")
	contractInstance, err := stor.NewStor(contractAddress, client)
	if err != nil {
		panic(err)
	}

	job.CallStor(client, contractInstance)
}

package job

import (
	"DAPP-job/stor"
	"context"
	"crypto/ecdsa"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// 部署计数器合约并返回合约实例
func DeployStor(client *ethclient.Client) *stor.Stor {
	privateKey, err := crypto.HexToECDSA("2e757fb53de0801845d2b20d87eb249663574acab3889f4f90ed4d1e072efeff")
	if err != nil {
		log.Fatal(err)
	}
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)     // in wei
	auth.GasLimit = uint64(300000) // in units
	auth.GasPrice = gasPrice
	address, tx, instance, err := stor.DeployStor(auth, client)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Contract address:", address.Hex())
	log.Println("Transaction hash:", tx.Hash().Hex())
	return instance
}

// 调用合约计数器方法
func CallStor(client *ethclient.Client, instance *stor.Stor) {
	privateKey, err := crypto.HexToECDSA("2e757fb53de0801845d2b20d87eb249663574acab3889f4f90ed4d1e072efeff")
	if err != nil {
		log.Fatal(err)
	}
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("error casting public key to ECDSA")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 创建交易选项
	auth := &bind.TransactOpts{
		From: fromAddress,
		Signer: func(address common.Address, tx *types.Transaction) (*types.Transaction, error) {
			return types.SignTx(tx, types.NewEIP155Signer(big.NewInt(11155111)), privateKey)
		},
		GasLimit: 300000,
		GasPrice: gasPrice,
		Context:  context.Background(),
	}

	// 调用 increment 方法
	tx, err := instance.Increment(auth)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Transaction sent:", tx.Hash().Hex())

	// 获取当前计数值
	callOpts := &bind.CallOpts{
		Pending: false, // 使用最新确认的区块
	}

	count, err := instance.Count(callOpts)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Current count:", count)
}

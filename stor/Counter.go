// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package stor

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// StorMetaData contains all meta data concerning the Stor contract.
var StorMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"count\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"increment\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x6080604052348015600e575f5ffd5b5061012f8061001c5f395ff3fe6080604052348015600e575f5ffd5b50600436106030575f3560e01c806306661abd146034578063d09de08a14604e575b5f5ffd5b603a6056565b604051604591906089565b60405180910390f35b6054605b565b005b5f5481565b60015f5f828254606a919060cd565b92505081905550565b5f819050919050565b6083816073565b82525050565b5f602082019050609a5f830184607c565b92915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f60d5826073565b915060de836073565b925082820190508082111560f35760f260a0565b5b9291505056fea2646970667358221220ff659cca37f492d541aa3941350a677dc8bc57ec07b5580fcfba2d5e58b2052564736f6c63430008210033",
}

// StorABI is the input ABI used to generate the binding from.
// Deprecated: Use StorMetaData.ABI instead.
var StorABI = StorMetaData.ABI

// StorBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use StorMetaData.Bin instead.
var StorBin = StorMetaData.Bin

// DeployStor deploys a new Ethereum contract, binding an instance of Stor to it.
func DeployStor(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Stor, error) {
	parsed, err := StorMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(StorBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Stor{StorCaller: StorCaller{contract: contract}, StorTransactor: StorTransactor{contract: contract}, StorFilterer: StorFilterer{contract: contract}}, nil
}

// Stor is an auto generated Go binding around an Ethereum contract.
type Stor struct {
	StorCaller     // Read-only binding to the contract
	StorTransactor // Write-only binding to the contract
	StorFilterer   // Log filterer for contract events
}

// StorCaller is an auto generated read-only Go binding around an Ethereum contract.
type StorCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StorTransactor is an auto generated write-only Go binding around an Ethereum contract.
type StorTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StorFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type StorFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StorSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type StorSession struct {
	Contract     *Stor             // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// StorCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type StorCallerSession struct {
	Contract *StorCaller   // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// StorTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type StorTransactorSession struct {
	Contract     *StorTransactor   // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// StorRaw is an auto generated low-level Go binding around an Ethereum contract.
type StorRaw struct {
	Contract *Stor // Generic contract binding to access the raw methods on
}

// StorCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type StorCallerRaw struct {
	Contract *StorCaller // Generic read-only contract binding to access the raw methods on
}

// StorTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type StorTransactorRaw struct {
	Contract *StorTransactor // Generic write-only contract binding to access the raw methods on
}

// NewStor creates a new instance of Stor, bound to a specific deployed contract.
func NewStor(address common.Address, backend bind.ContractBackend) (*Stor, error) {
	contract, err := bindStor(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Stor{StorCaller: StorCaller{contract: contract}, StorTransactor: StorTransactor{contract: contract}, StorFilterer: StorFilterer{contract: contract}}, nil
}

// NewStorCaller creates a new read-only instance of Stor, bound to a specific deployed contract.
func NewStorCaller(address common.Address, caller bind.ContractCaller) (*StorCaller, error) {
	contract, err := bindStor(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &StorCaller{contract: contract}, nil
}

// NewStorTransactor creates a new write-only instance of Stor, bound to a specific deployed contract.
func NewStorTransactor(address common.Address, transactor bind.ContractTransactor) (*StorTransactor, error) {
	contract, err := bindStor(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &StorTransactor{contract: contract}, nil
}

// NewStorFilterer creates a new log filterer instance of Stor, bound to a specific deployed contract.
func NewStorFilterer(address common.Address, filterer bind.ContractFilterer) (*StorFilterer, error) {
	contract, err := bindStor(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &StorFilterer{contract: contract}, nil
}

// bindStor binds a generic wrapper to an already deployed contract.
func bindStor(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := StorMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Stor *StorRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Stor.Contract.StorCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Stor *StorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stor.Contract.StorTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Stor *StorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Stor.Contract.StorTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Stor *StorCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Stor.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Stor *StorTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stor.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Stor *StorTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Stor.Contract.contract.Transact(opts, method, params...)
}

// Count is a free data retrieval call binding the contract method 0x06661abd.
//
// Solidity: function count() view returns(uint256)
func (_Stor *StorCaller) Count(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Stor.contract.Call(opts, &out, "count")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Count is a free data retrieval call binding the contract method 0x06661abd.
//
// Solidity: function count() view returns(uint256)
func (_Stor *StorSession) Count() (*big.Int, error) {
	return _Stor.Contract.Count(&_Stor.CallOpts)
}

// Count is a free data retrieval call binding the contract method 0x06661abd.
//
// Solidity: function count() view returns(uint256)
func (_Stor *StorCallerSession) Count() (*big.Int, error) {
	return _Stor.Contract.Count(&_Stor.CallOpts)
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Stor *StorTransactor) Increment(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stor.contract.Transact(opts, "increment")
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Stor *StorSession) Increment() (*types.Transaction, error) {
	return _Stor.Contract.Increment(&_Stor.TransactOpts)
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Stor *StorTransactorSession) Increment() (*types.Transaction, error) {
	return _Stor.Contract.Increment(&_Stor.TransactOpts)
}

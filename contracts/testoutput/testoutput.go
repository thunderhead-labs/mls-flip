// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package testoutput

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

// TestoutputMetaData contains all meta data concerning the Testoutput contract.
var TestoutputMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_validators\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getValidators\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"validators\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561001057600080fd5b506040516105723803806105728339818101604052810190610032919061016c565b806000908051906020019061004892919061004f565b50506102ac565b82805482825590600052602060002090810192821561008b579160200282015b8281111561008a57825182559160200191906001019061006f565b5b509050610098919061009c565b5090565b5b808211156100b557600081600090555060010161009d565b5090565b60006100cc6100c7846101da565b6101b5565b905080838252602082019050828560208602820111156100ef576100ee610275565b5b60005b8581101561011f57816101058882610157565b8452602084019350602083019250506001810190506100f2565b5050509392505050565b600082601f83011261013e5761013d610270565b5b815161014e8482602086016100b9565b91505092915050565b60008151905061016681610295565b92915050565b6000602082840312156101825761018161027f565b5b600082015167ffffffffffffffff8111156101a05761019f61027a565b5b6101ac84828501610129565b91505092915050565b60006101bf6101d0565b90506101cb8282610210565b919050565b6000604051905090565b600067ffffffffffffffff8211156101f5576101f4610241565b5b602082029050602081019050919050565b6000819050919050565b61021982610284565b810181811067ffffffffffffffff8211171561023857610237610241565b5b80604052505050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b600080fd5b600080fd5b600080fd5b600080fd5b6000601f19601f8301169050919050565b61029e81610206565b81146102a957600080fd5b50565b6102b7806102bb6000396000f3fe608060405234801561001057600080fd5b50600436106100365760003560e01c806335aa2e441461003b578063b7ab4db51461006b575b600080fd5b6100556004803603810190610050919061011a565b610089565b60405161006291906101fd565b60405180910390f35b6100736100ad565b60405161008091906101db565b60405180910390f35b6000818154811061009957600080fd5b906000526020600020016000915090505481565b606060008054806020026020016040519081016040528092919081815260200182805480156100fb57602002820191906000526020600020905b8154815260200190600101908083116100e7575b5050505050905090565b6000813590506101148161026a565b92915050565b6000602082840312156101305761012f610265565b5b600061013e84828501610105565b91505092915050565b600061015383836101bd565b60208301905092915050565b600061016a82610228565b6101748185610240565b935061017f83610218565b8060005b838110156101b05781516101978882610147565b97506101a283610233565b925050600181019050610183565b5085935050505092915050565b6101c681610251565b82525050565b6101d581610251565b82525050565b600060208201905081810360008301526101f5818461015f565b905092915050565b600060208201905061021260008301846101cc565b92915050565b6000819050602082019050919050565b600081519050919050565b6000602082019050919050565b600082825260208201905092915050565b6000819050919050565b6000819050919050565b600080fd5b6102738161025b565b811461027e57600080fd5b5056fea2646970667358221220ec8498aeb0050c77ba6ae2ccc145204611df1590adbb73239bb90371feab422a64736f6c63430008070033",
}

// TestoutputABI is the input ABI used to generate the binding from.
// Deprecated: Use TestoutputMetaData.ABI instead.
var TestoutputABI = TestoutputMetaData.ABI

// TestoutputBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use TestoutputMetaData.Bin instead.
var TestoutputBin = TestoutputMetaData.Bin

// DeployTestoutput deploys a new Ethereum contract, binding an instance of Testoutput to it.
func DeployTestoutput(auth *bind.TransactOpts, backend bind.ContractBackend, _validators [][32]byte) (common.Address, *types.Transaction, *Testoutput, error) {
	parsed, err := TestoutputMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(TestoutputBin), backend, _validators)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Testoutput{TestoutputCaller: TestoutputCaller{contract: contract}, TestoutputTransactor: TestoutputTransactor{contract: contract}, TestoutputFilterer: TestoutputFilterer{contract: contract}}, nil
}

// Testoutput is an auto generated Go binding around an Ethereum contract.
type Testoutput struct {
	TestoutputCaller     // Read-only binding to the contract
	TestoutputTransactor // Write-only binding to the contract
	TestoutputFilterer   // Log filterer for contract events
}

// TestoutputCaller is an auto generated read-only Go binding around an Ethereum contract.
type TestoutputCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TestoutputTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TestoutputTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TestoutputFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TestoutputFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TestoutputSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TestoutputSession struct {
	Contract     *Testoutput       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TestoutputCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TestoutputCallerSession struct {
	Contract *TestoutputCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// TestoutputTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TestoutputTransactorSession struct {
	Contract     *TestoutputTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// TestoutputRaw is an auto generated low-level Go binding around an Ethereum contract.
type TestoutputRaw struct {
	Contract *Testoutput // Generic contract binding to access the raw methods on
}

// TestoutputCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TestoutputCallerRaw struct {
	Contract *TestoutputCaller // Generic read-only contract binding to access the raw methods on
}

// TestoutputTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TestoutputTransactorRaw struct {
	Contract *TestoutputTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTestoutput creates a new instance of Testoutput, bound to a specific deployed contract.
func NewTestoutput(address common.Address, backend bind.ContractBackend) (*Testoutput, error) {
	contract, err := bindTestoutput(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Testoutput{TestoutputCaller: TestoutputCaller{contract: contract}, TestoutputTransactor: TestoutputTransactor{contract: contract}, TestoutputFilterer: TestoutputFilterer{contract: contract}}, nil
}

// NewTestoutputCaller creates a new read-only instance of Testoutput, bound to a specific deployed contract.
func NewTestoutputCaller(address common.Address, caller bind.ContractCaller) (*TestoutputCaller, error) {
	contract, err := bindTestoutput(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TestoutputCaller{contract: contract}, nil
}

// NewTestoutputTransactor creates a new write-only instance of Testoutput, bound to a specific deployed contract.
func NewTestoutputTransactor(address common.Address, transactor bind.ContractTransactor) (*TestoutputTransactor, error) {
	contract, err := bindTestoutput(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TestoutputTransactor{contract: contract}, nil
}

// NewTestoutputFilterer creates a new log filterer instance of Testoutput, bound to a specific deployed contract.
func NewTestoutputFilterer(address common.Address, filterer bind.ContractFilterer) (*TestoutputFilterer, error) {
	contract, err := bindTestoutput(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TestoutputFilterer{contract: contract}, nil
}

// bindTestoutput binds a generic wrapper to an already deployed contract.
func bindTestoutput(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TestoutputMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Testoutput *TestoutputRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Testoutput.Contract.TestoutputCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Testoutput *TestoutputRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Testoutput.Contract.TestoutputTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Testoutput *TestoutputRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Testoutput.Contract.TestoutputTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Testoutput *TestoutputCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Testoutput.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Testoutput *TestoutputTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Testoutput.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Testoutput *TestoutputTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Testoutput.Contract.contract.Transact(opts, method, params...)
}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(bytes32[])
func (_Testoutput *TestoutputCaller) GetValidators(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _Testoutput.contract.Call(opts, &out, "getValidators")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(bytes32[])
func (_Testoutput *TestoutputSession) GetValidators() ([][32]byte, error) {
	return _Testoutput.Contract.GetValidators(&_Testoutput.CallOpts)
}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(bytes32[])
func (_Testoutput *TestoutputCallerSession) GetValidators() ([][32]byte, error) {
	return _Testoutput.Contract.GetValidators(&_Testoutput.CallOpts)
}

// Validators is a free data retrieval call binding the contract method 0x35aa2e44.
//
// Solidity: function validators(uint256 ) view returns(bytes32)
func (_Testoutput *TestoutputCaller) Validators(opts *bind.CallOpts, arg0 *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _Testoutput.contract.Call(opts, &out, "validators", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Validators is a free data retrieval call binding the contract method 0x35aa2e44.
//
// Solidity: function validators(uint256 ) view returns(bytes32)
func (_Testoutput *TestoutputSession) Validators(arg0 *big.Int) ([32]byte, error) {
	return _Testoutput.Contract.Validators(&_Testoutput.CallOpts, arg0)
}

// Validators is a free data retrieval call binding the contract method 0x35aa2e44.
//
// Solidity: function validators(uint256 ) view returns(bytes32)
func (_Testoutput *TestoutputCallerSession) Validators(arg0 *big.Int) ([32]byte, error) {
	return _Testoutput.Contract.Validators(&_Testoutput.CallOpts, arg0)
}

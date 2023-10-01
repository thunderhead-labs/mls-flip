// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package testrebaser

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

// TestrebaserMetaData contains all meta data concerning the Testrebaser contract.
var TestrebaserMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"addresses_\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"epoch_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"epoch\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"validatorBalances\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes32[]\",\"name\":\"addresses\",\"type\":\"bytes32[]\"},{\"internalType\":\"bool\",\"name\":\"takeFee\",\"type\":\"bool\"}],\"name\":\"rebase\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"takeFee_\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"validatorBalances_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561001057600080fd5b5061055b806100206000396000f3fe608060405234801561001057600080fd5b50600436106100575760003560e01c8063a98eb31b1461005c578063bf11d0b01461007a578063c47f6de914610098578063f063b32d146100c8578063f9a4a267146100e4575b600080fd5b610064610114565b604051610071919061046d565b60405180910390f35b610082610127565b60405161008f91906104a3565b60405180910390f35b6100b260048036038101906100ad919061036c565b61012d565b6040516100bf91906104a3565b60405180910390f35b6100e260048036038101906100dd9190610399565b610151565b005b6100fe60048036038101906100f9919061036c565b61019e565b60405161010b9190610488565b60405180910390f35b600360009054906101000a900460ff1681565b60005481565b6001818154811061013d57600080fd5b906000526020600020016000915090505481565b856000819055508484600191906101699291906101c2565b5082826002919061017b92919061020f565b5080600360006101000a81548160ff021916908315150217905550505050505050565b600281815481106101ae57600080fd5b906000526020600020016000915090505481565b8280548282559060005260206000209081019282156101fe579160200282015b828111156101fd5782358255916020019190600101906101e2565b5b50905061020b919061025c565b5090565b82805482825590600052602060002090810192821561024b579160200282015b8281111561024a57823582559160200191906001019061022f565b5b5090506102589190610279565b5090565b5b8082111561027557600081600090555060010161025d565b5090565b5b8082111561029257600081600090555060010161027a565b5090565b60008083601f8401126102ac576102ab6104e3565b5b8235905067ffffffffffffffff8111156102c9576102c86104de565b5b6020830191508360208202830111156102e5576102e46104e8565b5b9250929050565b60008083601f840112610302576103016104e3565b5b8235905067ffffffffffffffff81111561031f5761031e6104de565b5b60208301915083602082028301111561033b5761033a6104e8565b5b9250929050565b600081359050610351816104f7565b92915050565b6000813590506103668161050e565b92915050565b600060208284031215610382576103816104f2565b5b600061039084828501610357565b91505092915050565b600080600080600080608087890312156103b6576103b56104f2565b5b60006103c489828a01610357565b965050602087013567ffffffffffffffff8111156103e5576103e46104ed565b5b6103f189828a016102ec565b9550955050604087013567ffffffffffffffff811115610414576104136104ed565b5b61042089828a01610296565b9350935050606061043389828a01610342565b9150509295509295509295565b610449816104be565b82525050565b610458816104ca565b82525050565b610467816104d4565b82525050565b60006020820190506104826000830184610440565b92915050565b600060208201905061049d600083018461044f565b92915050565b60006020820190506104b8600083018461045e565b92915050565b60008115159050919050565b6000819050919050565b6000819050919050565b600080fd5b600080fd5b600080fd5b600080fd5b600080fd5b610500816104be565b811461050b57600080fd5b50565b610517816104d4565b811461052257600080fd5b5056fea2646970667358221220b926fd8cfea6bf8088bf7412fa79e64b41c5307d8a8cb57b2ca94f87470d4b0a64736f6c63430008070033",
}

// TestrebaserABI is the input ABI used to generate the binding from.
// Deprecated: Use TestrebaserMetaData.ABI instead.
var TestrebaserABI = TestrebaserMetaData.ABI

// TestrebaserBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use TestrebaserMetaData.Bin instead.
var TestrebaserBin = TestrebaserMetaData.Bin

// DeployTestrebaser deploys a new Ethereum contract, binding an instance of Testrebaser to it.
func DeployTestrebaser(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Testrebaser, error) {
	parsed, err := TestrebaserMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(TestrebaserBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Testrebaser{TestrebaserCaller: TestrebaserCaller{contract: contract}, TestrebaserTransactor: TestrebaserTransactor{contract: contract}, TestrebaserFilterer: TestrebaserFilterer{contract: contract}}, nil
}

// Testrebaser is an auto generated Go binding around an Ethereum contract.
type Testrebaser struct {
	TestrebaserCaller     // Read-only binding to the contract
	TestrebaserTransactor // Write-only binding to the contract
	TestrebaserFilterer   // Log filterer for contract events
}

// TestrebaserCaller is an auto generated read-only Go binding around an Ethereum contract.
type TestrebaserCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TestrebaserTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TestrebaserTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TestrebaserFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TestrebaserFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TestrebaserSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TestrebaserSession struct {
	Contract     *Testrebaser      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TestrebaserCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TestrebaserCallerSession struct {
	Contract *TestrebaserCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// TestrebaserTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TestrebaserTransactorSession struct {
	Contract     *TestrebaserTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// TestrebaserRaw is an auto generated low-level Go binding around an Ethereum contract.
type TestrebaserRaw struct {
	Contract *Testrebaser // Generic contract binding to access the raw methods on
}

// TestrebaserCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TestrebaserCallerRaw struct {
	Contract *TestrebaserCaller // Generic read-only contract binding to access the raw methods on
}

// TestrebaserTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TestrebaserTransactorRaw struct {
	Contract *TestrebaserTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTestrebaser creates a new instance of Testrebaser, bound to a specific deployed contract.
func NewTestrebaser(address common.Address, backend bind.ContractBackend) (*Testrebaser, error) {
	contract, err := bindTestrebaser(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Testrebaser{TestrebaserCaller: TestrebaserCaller{contract: contract}, TestrebaserTransactor: TestrebaserTransactor{contract: contract}, TestrebaserFilterer: TestrebaserFilterer{contract: contract}}, nil
}

// NewTestrebaserCaller creates a new read-only instance of Testrebaser, bound to a specific deployed contract.
func NewTestrebaserCaller(address common.Address, caller bind.ContractCaller) (*TestrebaserCaller, error) {
	contract, err := bindTestrebaser(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TestrebaserCaller{contract: contract}, nil
}

// NewTestrebaserTransactor creates a new write-only instance of Testrebaser, bound to a specific deployed contract.
func NewTestrebaserTransactor(address common.Address, transactor bind.ContractTransactor) (*TestrebaserTransactor, error) {
	contract, err := bindTestrebaser(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TestrebaserTransactor{contract: contract}, nil
}

// NewTestrebaserFilterer creates a new log filterer instance of Testrebaser, bound to a specific deployed contract.
func NewTestrebaserFilterer(address common.Address, filterer bind.ContractFilterer) (*TestrebaserFilterer, error) {
	contract, err := bindTestrebaser(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TestrebaserFilterer{contract: contract}, nil
}

// bindTestrebaser binds a generic wrapper to an already deployed contract.
func bindTestrebaser(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TestrebaserMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Testrebaser *TestrebaserRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Testrebaser.Contract.TestrebaserCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Testrebaser *TestrebaserRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Testrebaser.Contract.TestrebaserTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Testrebaser *TestrebaserRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Testrebaser.Contract.TestrebaserTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Testrebaser *TestrebaserCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Testrebaser.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Testrebaser *TestrebaserTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Testrebaser.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Testrebaser *TestrebaserTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Testrebaser.Contract.contract.Transact(opts, method, params...)
}

// Addresses is a free data retrieval call binding the contract method 0xf9a4a267.
//
// Solidity: function addresses_(uint256 ) view returns(bytes32)
func (_Testrebaser *TestrebaserCaller) Addresses(opts *bind.CallOpts, arg0 *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _Testrebaser.contract.Call(opts, &out, "addresses_", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Addresses is a free data retrieval call binding the contract method 0xf9a4a267.
//
// Solidity: function addresses_(uint256 ) view returns(bytes32)
func (_Testrebaser *TestrebaserSession) Addresses(arg0 *big.Int) ([32]byte, error) {
	return _Testrebaser.Contract.Addresses(&_Testrebaser.CallOpts, arg0)
}

// Addresses is a free data retrieval call binding the contract method 0xf9a4a267.
//
// Solidity: function addresses_(uint256 ) view returns(bytes32)
func (_Testrebaser *TestrebaserCallerSession) Addresses(arg0 *big.Int) ([32]byte, error) {
	return _Testrebaser.Contract.Addresses(&_Testrebaser.CallOpts, arg0)
}

// Epoch is a free data retrieval call binding the contract method 0xbf11d0b0.
//
// Solidity: function epoch_() view returns(uint256)
func (_Testrebaser *TestrebaserCaller) Epoch(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Testrebaser.contract.Call(opts, &out, "epoch_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Epoch is a free data retrieval call binding the contract method 0xbf11d0b0.
//
// Solidity: function epoch_() view returns(uint256)
func (_Testrebaser *TestrebaserSession) Epoch() (*big.Int, error) {
	return _Testrebaser.Contract.Epoch(&_Testrebaser.CallOpts)
}

// Epoch is a free data retrieval call binding the contract method 0xbf11d0b0.
//
// Solidity: function epoch_() view returns(uint256)
func (_Testrebaser *TestrebaserCallerSession) Epoch() (*big.Int, error) {
	return _Testrebaser.Contract.Epoch(&_Testrebaser.CallOpts)
}

// TakeFee is a free data retrieval call binding the contract method 0xa98eb31b.
//
// Solidity: function takeFee_() view returns(bool)
func (_Testrebaser *TestrebaserCaller) TakeFee(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Testrebaser.contract.Call(opts, &out, "takeFee_")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// TakeFee is a free data retrieval call binding the contract method 0xa98eb31b.
//
// Solidity: function takeFee_() view returns(bool)
func (_Testrebaser *TestrebaserSession) TakeFee() (bool, error) {
	return _Testrebaser.Contract.TakeFee(&_Testrebaser.CallOpts)
}

// TakeFee is a free data retrieval call binding the contract method 0xa98eb31b.
//
// Solidity: function takeFee_() view returns(bool)
func (_Testrebaser *TestrebaserCallerSession) TakeFee() (bool, error) {
	return _Testrebaser.Contract.TakeFee(&_Testrebaser.CallOpts)
}

// ValidatorBalances is a free data retrieval call binding the contract method 0xc47f6de9.
//
// Solidity: function validatorBalances_(uint256 ) view returns(uint256)
func (_Testrebaser *TestrebaserCaller) ValidatorBalances(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _Testrebaser.contract.Call(opts, &out, "validatorBalances_", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ValidatorBalances is a free data retrieval call binding the contract method 0xc47f6de9.
//
// Solidity: function validatorBalances_(uint256 ) view returns(uint256)
func (_Testrebaser *TestrebaserSession) ValidatorBalances(arg0 *big.Int) (*big.Int, error) {
	return _Testrebaser.Contract.ValidatorBalances(&_Testrebaser.CallOpts, arg0)
}

// ValidatorBalances is a free data retrieval call binding the contract method 0xc47f6de9.
//
// Solidity: function validatorBalances_(uint256 ) view returns(uint256)
func (_Testrebaser *TestrebaserCallerSession) ValidatorBalances(arg0 *big.Int) (*big.Int, error) {
	return _Testrebaser.Contract.ValidatorBalances(&_Testrebaser.CallOpts, arg0)
}

// Rebase is a paid mutator transaction binding the contract method 0xf063b32d.
//
// Solidity: function rebase(uint256 epoch, uint256[] validatorBalances, bytes32[] addresses, bool takeFee) returns()
func (_Testrebaser *TestrebaserTransactor) Rebase(opts *bind.TransactOpts, epoch *big.Int, validatorBalances []*big.Int, addresses [][32]byte, takeFee bool) (*types.Transaction, error) {
	return _Testrebaser.contract.Transact(opts, "rebase", epoch, validatorBalances, addresses, takeFee)
}

// Rebase is a paid mutator transaction binding the contract method 0xf063b32d.
//
// Solidity: function rebase(uint256 epoch, uint256[] validatorBalances, bytes32[] addresses, bool takeFee) returns()
func (_Testrebaser *TestrebaserSession) Rebase(epoch *big.Int, validatorBalances []*big.Int, addresses [][32]byte, takeFee bool) (*types.Transaction, error) {
	return _Testrebaser.Contract.Rebase(&_Testrebaser.TransactOpts, epoch, validatorBalances, addresses, takeFee)
}

// Rebase is a paid mutator transaction binding the contract method 0xf063b32d.
//
// Solidity: function rebase(uint256 epoch, uint256[] validatorBalances, bytes32[] addresses, bool takeFee) returns()
func (_Testrebaser *TestrebaserTransactorSession) Rebase(epoch *big.Int, validatorBalances []*big.Int, addresses [][32]byte, takeFee bool) (*types.Transaction, error) {
	return _Testrebaser.Contract.Rebase(&_Testrebaser.TransactOpts, epoch, validatorBalances, addresses, takeFee)
}

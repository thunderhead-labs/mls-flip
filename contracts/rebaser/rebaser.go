// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rebaser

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

// RebaserMetaData contains all meta data concerning the Rebaser contract.
var RebaserMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"stflip_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"burner_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"flip_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"output_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"rebaser_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"gov_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldGov\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newGov\",\"type\":\"address\"}],\"name\":\"NewGov\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldPendingGov\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newPendingGov\",\"type\":\"address\"}],\"name\":\"NewPendingGov\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldRebaser\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newRebaser\",\"type\":\"address\"}],\"name\":\"NewRebaser\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"SetRebase\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"_acceptGov\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pendingGov_\",\"type\":\"address\"}],\"name\":\"_setPendingGov\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"rebaser_\",\"type\":\"address\"}],\"name\":\"_setRebaser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"burner\",\"outputs\":[{\"internalType\":\"contractBurner\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"flip\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gov\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"output\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingGov\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rebaser\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"epoch\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"offchainBalance\",\"type\":\"uint256\"}],\"name\":\"setRebase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stflip\",\"outputs\":[{\"internalType\":\"contractstFlip\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60806040523480156200001157600080fd5b50604051620012ac380380620012ac8339818101604052810190620000379190620001df565b85600460006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555084600560006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555081600260006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550806000806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555083600660006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555082600360006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550505050505050620002ce565b600081519050620001d981620002b4565b92915050565b60008060008060008060c08789031215620001ff57620001fe620002af565b5b60006200020f89828a01620001c8565b96505060206200022289828a01620001c8565b95505060406200023589828a01620001c8565b94505060606200024889828a01620001c8565b93505060806200025b89828a01620001c8565b92505060a06200026e89828a01620001c8565b9150509295509295509295565b600062000288826200028f565b9050919050565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b600080fd5b620002bf816200027b565b8114620002cb57600080fd5b50565b610fce80620002de6000396000f3fe608060405234801561001057600080fd5b50600436106100a95760003560e01c806373f03dff1161007157806373f03dff14610130578063aacffefb1461014c578063cde4efa91461017c578063f025b2091461019a578063f20eaeb8146101b8578063fa8f3455146101d6576100a9565b806311fd8a83146100ae57806312d43a51146100cc57806325240810146100ea57806327810b6e146101085780634bda2e2014610126575b600080fd5b6100b66101f2565b6040516100c39190610c29565b60405180910390f35b6100d4610218565b6040516100e19190610c29565b60405180910390f35b6100f261023c565b6040516100ff9190610c29565b60405180910390f35b610110610262565b60405161011d9190610c6d565b60405180910390f35b61012e610288565b005b61014a60048036038101906101459190610b21565b61043e565b005b61016660048036038101906101619190610b7b565b61053b565b6040516101739190610cde565b60405180910390f35b610184610995565b6040516101919190610c88565b60405180910390f35b6101a26109bb565b6040516101af9190610ca3565b60405180910390f35b6101c06109e1565b6040516101cd9190610c29565b60405180910390f35b6101f060048036038101906101eb9190610b21565b610a07565b005b600260009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600560009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610318576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161030f90610cbe565b60405180910390fd5b60008060009054906101000a900473ffffffffffffffffffffffffffffffffffffffff169050600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff166000806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055506000600160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d55238160008054906101000a900473ffffffffffffffffffffffffffffffffffffffff16604051610433929190610c44565b60405180910390a150565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461049657600080fd5b6000600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905081600160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e818360405161052f929190610c44565b60405180910390a15050565b6000600260009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614806105e4575060008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16145b6105ed57600080fd5b6000600560009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16635fc631026040518163ffffffff1660e01b8152600401602060405180830381600087803b15801561065957600080fd5b505af115801561066d573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906106919190610b4e565b90506000600460009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff166397d63f936040518163ffffffff1660e01b8152600401602060405180830381600087803b1580156106ff57600080fd5b505af1158015610713573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906107379190610b4e565b90506000600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff166370a08231600360009054906101000a900473ffffffffffffffffffffffffffffffffffffffff166040518263ffffffff1660e01b81526004016107b89190610c29565b60206040518083038186803b1580156107d057600080fd5b505afa1580156107e4573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906108089190610b4e565b90506000600460009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff166364dd48f56040518163ffffffff1660e01b815260040160206040518083038186803b15801561087457600080fd5b505afa158015610888573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906108ac9190610b4e565b8285886108b99190610e14565b6108c39190610d33565b6108cd9190610dba565b9050600460009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663aacffefb88858461091a9190610d89565b6040518363ffffffff1660e01b8152600401610937929190610cf9565b602060405180830381600087803b15801561095157600080fd5b505af1158015610965573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906109899190610b4e565b94505050505092915050565b600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600460009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600360009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610a5f57600080fd5b600081905081600260006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f51f448520e2183de499e224808a409ee01a1f380edb2e8497572320c150305458183604051610ad6929190610c44565b60405180910390a15050565b600081359050610af181610f6a565b92915050565b600081359050610b0681610f81565b92915050565b600081519050610b1b81610f81565b92915050565b600060208284031215610b3757610b36610f3c565b5b6000610b4584828501610ae2565b91505092915050565b600060208284031215610b6457610b63610f3c565b5b6000610b7284828501610b0c565b91505092915050565b60008060408385031215610b9257610b91610f3c565b5b6000610ba085828601610af7565b9250506020610bb185828601610af7565b9150509250929050565b610bc481610e48565b82525050565b610bd381610e84565b82525050565b610be281610e96565b82525050565b610bf181610ea8565b82525050565b6000610c04600883610d22565b9150610c0f82610f41565b602082019050919050565b610c2381610e7a565b82525050565b6000602082019050610c3e6000830184610bbb565b92915050565b6000604082019050610c596000830185610bbb565b610c666020830184610bbb565b9392505050565b6000602082019050610c826000830184610bca565b92915050565b6000602082019050610c9d6000830184610bd9565b92915050565b6000602082019050610cb86000830184610be8565b92915050565b60006020820190508181036000830152610cd781610bf7565b9050919050565b6000602082019050610cf36000830184610c1a565b92915050565b6000604082019050610d0e6000830185610c1a565b610d1b6020830184610c1a565b9392505050565b600082825260208201905092915050565b6000610d3e82610e7a565b9150610d4983610e7a565b9250827fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff03821115610d7e57610d7d610ede565b5b828201905092915050565b6000610d9482610e7a565b9150610d9f83610e7a565b925082610daf57610dae610f0d565b5b828204905092915050565b6000610dc582610e7a565b9150610dd083610e7a565b9250817fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0483118215151615610e0957610e08610ede565b5b828202905092915050565b6000610e1f82610e7a565b9150610e2a83610e7a565b925082821015610e3d57610e3c610ede565b5b828203905092915050565b6000610e5382610e5a565b9050919050565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b6000819050919050565b6000610e8f82610eba565b9050919050565b6000610ea182610eba565b9050919050565b6000610eb382610eba565b9050919050565b6000610ec582610ecc565b9050919050565b6000610ed782610e5a565b9050919050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601260045260246000fd5b600080fd5b7f2170656e64696e67000000000000000000000000000000000000000000000000600082015250565b610f7381610e48565b8114610f7e57600080fd5b50565b610f8a81610e7a565b8114610f9557600080fd5b5056fea2646970667358221220e7e036e9ab68aae007a38f2361057e5b61d52d4b2c5575bc78677bfe456395d464736f6c63430008070033",
}

// RebaserABI is the input ABI used to generate the binding from.
// Deprecated: Use RebaserMetaData.ABI instead.
var RebaserABI = RebaserMetaData.ABI

// RebaserBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use RebaserMetaData.Bin instead.
var RebaserBin = RebaserMetaData.Bin

// DeployRebaser deploys a new Ethereum contract, binding an instance of Rebaser to it.
func DeployRebaser(auth *bind.TransactOpts, backend bind.ContractBackend, stflip_ common.Address, burner_ common.Address, flip_ common.Address, output_ common.Address, rebaser_ common.Address, gov_ common.Address) (common.Address, *types.Transaction, *Rebaser, error) {
	parsed, err := RebaserMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(RebaserBin), backend, stflip_, burner_, flip_, output_, rebaser_, gov_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Rebaser{RebaserCaller: RebaserCaller{contract: contract}, RebaserTransactor: RebaserTransactor{contract: contract}, RebaserFilterer: RebaserFilterer{contract: contract}}, nil
}

// Rebaser is an auto generated Go binding around an Ethereum contract.
type Rebaser struct {
	RebaserCaller     // Read-only binding to the contract
	RebaserTransactor // Write-only binding to the contract
	RebaserFilterer   // Log filterer for contract events
}

// RebaserCaller is an auto generated read-only Go binding around an Ethereum contract.
type RebaserCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RebaserTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RebaserTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RebaserFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RebaserFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RebaserSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RebaserSession struct {
	Contract     *Rebaser          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RebaserCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RebaserCallerSession struct {
	Contract *RebaserCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// RebaserTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RebaserTransactorSession struct {
	Contract     *RebaserTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// RebaserRaw is an auto generated low-level Go binding around an Ethereum contract.
type RebaserRaw struct {
	Contract *Rebaser // Generic contract binding to access the raw methods on
}

// RebaserCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RebaserCallerRaw struct {
	Contract *RebaserCaller // Generic read-only contract binding to access the raw methods on
}

// RebaserTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RebaserTransactorRaw struct {
	Contract *RebaserTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRebaser creates a new instance of Rebaser, bound to a specific deployed contract.
func NewRebaser(address common.Address, backend bind.ContractBackend) (*Rebaser, error) {
	contract, err := bindRebaser(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Rebaser{RebaserCaller: RebaserCaller{contract: contract}, RebaserTransactor: RebaserTransactor{contract: contract}, RebaserFilterer: RebaserFilterer{contract: contract}}, nil
}

// NewRebaserCaller creates a new read-only instance of Rebaser, bound to a specific deployed contract.
func NewRebaserCaller(address common.Address, caller bind.ContractCaller) (*RebaserCaller, error) {
	contract, err := bindRebaser(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RebaserCaller{contract: contract}, nil
}

// NewRebaserTransactor creates a new write-only instance of Rebaser, bound to a specific deployed contract.
func NewRebaserTransactor(address common.Address, transactor bind.ContractTransactor) (*RebaserTransactor, error) {
	contract, err := bindRebaser(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RebaserTransactor{contract: contract}, nil
}

// NewRebaserFilterer creates a new log filterer instance of Rebaser, bound to a specific deployed contract.
func NewRebaserFilterer(address common.Address, filterer bind.ContractFilterer) (*RebaserFilterer, error) {
	contract, err := bindRebaser(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RebaserFilterer{contract: contract}, nil
}

// bindRebaser binds a generic wrapper to an already deployed contract.
func bindRebaser(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RebaserMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Rebaser *RebaserRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Rebaser.Contract.RebaserCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Rebaser *RebaserRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Rebaser.Contract.RebaserTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Rebaser *RebaserRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Rebaser.Contract.RebaserTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Rebaser *RebaserCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Rebaser.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Rebaser *RebaserTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Rebaser.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Rebaser *RebaserTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Rebaser.Contract.contract.Transact(opts, method, params...)
}

// Burner is a free data retrieval call binding the contract method 0x27810b6e.
//
// Solidity: function burner() view returns(address)
func (_Rebaser *RebaserCaller) Burner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "burner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Burner is a free data retrieval call binding the contract method 0x27810b6e.
//
// Solidity: function burner() view returns(address)
func (_Rebaser *RebaserSession) Burner() (common.Address, error) {
	return _Rebaser.Contract.Burner(&_Rebaser.CallOpts)
}

// Burner is a free data retrieval call binding the contract method 0x27810b6e.
//
// Solidity: function burner() view returns(address)
func (_Rebaser *RebaserCallerSession) Burner() (common.Address, error) {
	return _Rebaser.Contract.Burner(&_Rebaser.CallOpts)
}

// Flip is a free data retrieval call binding the contract method 0xcde4efa9.
//
// Solidity: function flip() view returns(address)
func (_Rebaser *RebaserCaller) Flip(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "flip")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Flip is a free data retrieval call binding the contract method 0xcde4efa9.
//
// Solidity: function flip() view returns(address)
func (_Rebaser *RebaserSession) Flip() (common.Address, error) {
	return _Rebaser.Contract.Flip(&_Rebaser.CallOpts)
}

// Flip is a free data retrieval call binding the contract method 0xcde4efa9.
//
// Solidity: function flip() view returns(address)
func (_Rebaser *RebaserCallerSession) Flip() (common.Address, error) {
	return _Rebaser.Contract.Flip(&_Rebaser.CallOpts)
}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_Rebaser *RebaserCaller) Gov(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "gov")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_Rebaser *RebaserSession) Gov() (common.Address, error) {
	return _Rebaser.Contract.Gov(&_Rebaser.CallOpts)
}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_Rebaser *RebaserCallerSession) Gov() (common.Address, error) {
	return _Rebaser.Contract.Gov(&_Rebaser.CallOpts)
}

// Output is a free data retrieval call binding the contract method 0xf20eaeb8.
//
// Solidity: function output() view returns(address)
func (_Rebaser *RebaserCaller) Output(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "output")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Output is a free data retrieval call binding the contract method 0xf20eaeb8.
//
// Solidity: function output() view returns(address)
func (_Rebaser *RebaserSession) Output() (common.Address, error) {
	return _Rebaser.Contract.Output(&_Rebaser.CallOpts)
}

// Output is a free data retrieval call binding the contract method 0xf20eaeb8.
//
// Solidity: function output() view returns(address)
func (_Rebaser *RebaserCallerSession) Output() (common.Address, error) {
	return _Rebaser.Contract.Output(&_Rebaser.CallOpts)
}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_Rebaser *RebaserCaller) PendingGov(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "pendingGov")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_Rebaser *RebaserSession) PendingGov() (common.Address, error) {
	return _Rebaser.Contract.PendingGov(&_Rebaser.CallOpts)
}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_Rebaser *RebaserCallerSession) PendingGov() (common.Address, error) {
	return _Rebaser.Contract.PendingGov(&_Rebaser.CallOpts)
}

// Rebaser is a free data retrieval call binding the contract method 0x11fd8a83.
//
// Solidity: function rebaser() view returns(address)
func (_Rebaser *RebaserCaller) Rebaser(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "rebaser")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Rebaser is a free data retrieval call binding the contract method 0x11fd8a83.
//
// Solidity: function rebaser() view returns(address)
func (_Rebaser *RebaserSession) Rebaser() (common.Address, error) {
	return _Rebaser.Contract.Rebaser(&_Rebaser.CallOpts)
}

// Rebaser is a free data retrieval call binding the contract method 0x11fd8a83.
//
// Solidity: function rebaser() view returns(address)
func (_Rebaser *RebaserCallerSession) Rebaser() (common.Address, error) {
	return _Rebaser.Contract.Rebaser(&_Rebaser.CallOpts)
}

// Stflip is a free data retrieval call binding the contract method 0xf025b209.
//
// Solidity: function stflip() view returns(address)
func (_Rebaser *RebaserCaller) Stflip(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "stflip")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Stflip is a free data retrieval call binding the contract method 0xf025b209.
//
// Solidity: function stflip() view returns(address)
func (_Rebaser *RebaserSession) Stflip() (common.Address, error) {
	return _Rebaser.Contract.Stflip(&_Rebaser.CallOpts)
}

// Stflip is a free data retrieval call binding the contract method 0xf025b209.
//
// Solidity: function stflip() view returns(address)
func (_Rebaser *RebaserCallerSession) Stflip() (common.Address, error) {
	return _Rebaser.Contract.Stflip(&_Rebaser.CallOpts)
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_Rebaser *RebaserTransactor) AcceptGov(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Rebaser.contract.Transact(opts, "_acceptGov")
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_Rebaser *RebaserSession) AcceptGov() (*types.Transaction, error) {
	return _Rebaser.Contract.AcceptGov(&_Rebaser.TransactOpts)
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_Rebaser *RebaserTransactorSession) AcceptGov() (*types.Transaction, error) {
	return _Rebaser.Contract.AcceptGov(&_Rebaser.TransactOpts)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_Rebaser *RebaserTransactor) SetPendingGov(opts *bind.TransactOpts, pendingGov_ common.Address) (*types.Transaction, error) {
	return _Rebaser.contract.Transact(opts, "_setPendingGov", pendingGov_)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_Rebaser *RebaserSession) SetPendingGov(pendingGov_ common.Address) (*types.Transaction, error) {
	return _Rebaser.Contract.SetPendingGov(&_Rebaser.TransactOpts, pendingGov_)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_Rebaser *RebaserTransactorSession) SetPendingGov(pendingGov_ common.Address) (*types.Transaction, error) {
	return _Rebaser.Contract.SetPendingGov(&_Rebaser.TransactOpts, pendingGov_)
}

// SetRebaser is a paid mutator transaction binding the contract method 0xfa8f3455.
//
// Solidity: function _setRebaser(address rebaser_) returns()
func (_Rebaser *RebaserTransactor) SetRebaser(opts *bind.TransactOpts, rebaser_ common.Address) (*types.Transaction, error) {
	return _Rebaser.contract.Transact(opts, "_setRebaser", rebaser_)
}

// SetRebaser is a paid mutator transaction binding the contract method 0xfa8f3455.
//
// Solidity: function _setRebaser(address rebaser_) returns()
func (_Rebaser *RebaserSession) SetRebaser(rebaser_ common.Address) (*types.Transaction, error) {
	return _Rebaser.Contract.SetRebaser(&_Rebaser.TransactOpts, rebaser_)
}

// SetRebaser is a paid mutator transaction binding the contract method 0xfa8f3455.
//
// Solidity: function _setRebaser(address rebaser_) returns()
func (_Rebaser *RebaserTransactorSession) SetRebaser(rebaser_ common.Address) (*types.Transaction, error) {
	return _Rebaser.Contract.SetRebaser(&_Rebaser.TransactOpts, rebaser_)
}

// SetRebase is a paid mutator transaction binding the contract method 0xaacffefb.
//
// Solidity: function setRebase(uint256 epoch, uint256 offchainBalance) returns(uint256)
func (_Rebaser *RebaserTransactor) SetRebase(opts *bind.TransactOpts, epoch *big.Int, offchainBalance *big.Int) (*types.Transaction, error) {
	return _Rebaser.contract.Transact(opts, "setRebase", epoch, offchainBalance)
}

// SetRebase is a paid mutator transaction binding the contract method 0xaacffefb.
//
// Solidity: function setRebase(uint256 epoch, uint256 offchainBalance) returns(uint256)
func (_Rebaser *RebaserSession) SetRebase(epoch *big.Int, offchainBalance *big.Int) (*types.Transaction, error) {
	return _Rebaser.Contract.SetRebase(&_Rebaser.TransactOpts, epoch, offchainBalance)
}

// SetRebase is a paid mutator transaction binding the contract method 0xaacffefb.
//
// Solidity: function setRebase(uint256 epoch, uint256 offchainBalance) returns(uint256)
func (_Rebaser *RebaserTransactorSession) SetRebase(epoch *big.Int, offchainBalance *big.Int) (*types.Transaction, error) {
	return _Rebaser.Contract.SetRebase(&_Rebaser.TransactOpts, epoch, offchainBalance)
}

// RebaserNewGovIterator is returned from FilterNewGov and is used to iterate over the raw logs and unpacked data for NewGov events raised by the Rebaser contract.
type RebaserNewGovIterator struct {
	Event *RebaserNewGov // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RebaserNewGovIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RebaserNewGov)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RebaserNewGov)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RebaserNewGovIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RebaserNewGovIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RebaserNewGov represents a NewGov event raised by the Rebaser contract.
type RebaserNewGov struct {
	OldGov common.Address
	NewGov common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterNewGov is a free log retrieval operation binding the contract event 0x1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d5523.
//
// Solidity: event NewGov(address oldGov, address newGov)
func (_Rebaser *RebaserFilterer) FilterNewGov(opts *bind.FilterOpts) (*RebaserNewGovIterator, error) {

	logs, sub, err := _Rebaser.contract.FilterLogs(opts, "NewGov")
	if err != nil {
		return nil, err
	}
	return &RebaserNewGovIterator{contract: _Rebaser.contract, event: "NewGov", logs: logs, sub: sub}, nil
}

// WatchNewGov is a free log subscription operation binding the contract event 0x1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d5523.
//
// Solidity: event NewGov(address oldGov, address newGov)
func (_Rebaser *RebaserFilterer) WatchNewGov(opts *bind.WatchOpts, sink chan<- *RebaserNewGov) (event.Subscription, error) {

	logs, sub, err := _Rebaser.contract.WatchLogs(opts, "NewGov")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RebaserNewGov)
				if err := _Rebaser.contract.UnpackLog(event, "NewGov", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNewGov is a log parse operation binding the contract event 0x1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d5523.
//
// Solidity: event NewGov(address oldGov, address newGov)
func (_Rebaser *RebaserFilterer) ParseNewGov(log types.Log) (*RebaserNewGov, error) {
	event := new(RebaserNewGov)
	if err := _Rebaser.contract.UnpackLog(event, "NewGov", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RebaserNewPendingGovIterator is returned from FilterNewPendingGov and is used to iterate over the raw logs and unpacked data for NewPendingGov events raised by the Rebaser contract.
type RebaserNewPendingGovIterator struct {
	Event *RebaserNewPendingGov // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RebaserNewPendingGovIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RebaserNewPendingGov)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RebaserNewPendingGov)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RebaserNewPendingGovIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RebaserNewPendingGovIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RebaserNewPendingGov represents a NewPendingGov event raised by the Rebaser contract.
type RebaserNewPendingGov struct {
	OldPendingGov common.Address
	NewPendingGov common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterNewPendingGov is a free log retrieval operation binding the contract event 0x6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e.
//
// Solidity: event NewPendingGov(address oldPendingGov, address newPendingGov)
func (_Rebaser *RebaserFilterer) FilterNewPendingGov(opts *bind.FilterOpts) (*RebaserNewPendingGovIterator, error) {

	logs, sub, err := _Rebaser.contract.FilterLogs(opts, "NewPendingGov")
	if err != nil {
		return nil, err
	}
	return &RebaserNewPendingGovIterator{contract: _Rebaser.contract, event: "NewPendingGov", logs: logs, sub: sub}, nil
}

// WatchNewPendingGov is a free log subscription operation binding the contract event 0x6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e.
//
// Solidity: event NewPendingGov(address oldPendingGov, address newPendingGov)
func (_Rebaser *RebaserFilterer) WatchNewPendingGov(opts *bind.WatchOpts, sink chan<- *RebaserNewPendingGov) (event.Subscription, error) {

	logs, sub, err := _Rebaser.contract.WatchLogs(opts, "NewPendingGov")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RebaserNewPendingGov)
				if err := _Rebaser.contract.UnpackLog(event, "NewPendingGov", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNewPendingGov is a log parse operation binding the contract event 0x6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e.
//
// Solidity: event NewPendingGov(address oldPendingGov, address newPendingGov)
func (_Rebaser *RebaserFilterer) ParseNewPendingGov(log types.Log) (*RebaserNewPendingGov, error) {
	event := new(RebaserNewPendingGov)
	if err := _Rebaser.contract.UnpackLog(event, "NewPendingGov", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RebaserNewRebaserIterator is returned from FilterNewRebaser and is used to iterate over the raw logs and unpacked data for NewRebaser events raised by the Rebaser contract.
type RebaserNewRebaserIterator struct {
	Event *RebaserNewRebaser // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RebaserNewRebaserIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RebaserNewRebaser)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RebaserNewRebaser)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RebaserNewRebaserIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RebaserNewRebaserIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RebaserNewRebaser represents a NewRebaser event raised by the Rebaser contract.
type RebaserNewRebaser struct {
	OldRebaser common.Address
	NewRebaser common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterNewRebaser is a free log retrieval operation binding the contract event 0x51f448520e2183de499e224808a409ee01a1f380edb2e8497572320c15030545.
//
// Solidity: event NewRebaser(address oldRebaser, address newRebaser)
func (_Rebaser *RebaserFilterer) FilterNewRebaser(opts *bind.FilterOpts) (*RebaserNewRebaserIterator, error) {

	logs, sub, err := _Rebaser.contract.FilterLogs(opts, "NewRebaser")
	if err != nil {
		return nil, err
	}
	return &RebaserNewRebaserIterator{contract: _Rebaser.contract, event: "NewRebaser", logs: logs, sub: sub}, nil
}

// WatchNewRebaser is a free log subscription operation binding the contract event 0x51f448520e2183de499e224808a409ee01a1f380edb2e8497572320c15030545.
//
// Solidity: event NewRebaser(address oldRebaser, address newRebaser)
func (_Rebaser *RebaserFilterer) WatchNewRebaser(opts *bind.WatchOpts, sink chan<- *RebaserNewRebaser) (event.Subscription, error) {

	logs, sub, err := _Rebaser.contract.WatchLogs(opts, "NewRebaser")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RebaserNewRebaser)
				if err := _Rebaser.contract.UnpackLog(event, "NewRebaser", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNewRebaser is a log parse operation binding the contract event 0x51f448520e2183de499e224808a409ee01a1f380edb2e8497572320c15030545.
//
// Solidity: event NewRebaser(address oldRebaser, address newRebaser)
func (_Rebaser *RebaserFilterer) ParseNewRebaser(log types.Log) (*RebaserNewRebaser, error) {
	event := new(RebaserNewRebaser)
	if err := _Rebaser.contract.UnpackLog(event, "NewRebaser", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RebaserSetRebaseIterator is returned from FilterSetRebase and is used to iterate over the raw logs and unpacked data for SetRebase events raised by the Rebaser contract.
type RebaserSetRebaseIterator struct {
	Event *RebaserSetRebase // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RebaserSetRebaseIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RebaserSetRebase)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RebaserSetRebase)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RebaserSetRebaseIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RebaserSetRebaseIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RebaserSetRebase represents a SetRebase event raised by the Rebaser contract.
type RebaserSetRebase struct {
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSetRebase is a free log retrieval operation binding the contract event 0x173b18da4007c3db4cceb42015682657e8462b6fc5c25238c2bfe035a6946c31.
//
// Solidity: event SetRebase(address to, uint256 amount)
func (_Rebaser *RebaserFilterer) FilterSetRebase(opts *bind.FilterOpts) (*RebaserSetRebaseIterator, error) {

	logs, sub, err := _Rebaser.contract.FilterLogs(opts, "SetRebase")
	if err != nil {
		return nil, err
	}
	return &RebaserSetRebaseIterator{contract: _Rebaser.contract, event: "SetRebase", logs: logs, sub: sub}, nil
}

// WatchSetRebase is a free log subscription operation binding the contract event 0x173b18da4007c3db4cceb42015682657e8462b6fc5c25238c2bfe035a6946c31.
//
// Solidity: event SetRebase(address to, uint256 amount)
func (_Rebaser *RebaserFilterer) WatchSetRebase(opts *bind.WatchOpts, sink chan<- *RebaserSetRebase) (event.Subscription, error) {

	logs, sub, err := _Rebaser.contract.WatchLogs(opts, "SetRebase")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RebaserSetRebase)
				if err := _Rebaser.contract.UnpackLog(event, "SetRebase", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSetRebase is a log parse operation binding the contract event 0x173b18da4007c3db4cceb42015682657e8462b6fc5c25238c2bfe035a6946c31.
//
// Solidity: event SetRebase(address to, uint256 amount)
func (_Rebaser *RebaserFilterer) ParseSetRebase(log types.Log) (*RebaserSetRebase, error) {
	event := new(RebaserSetRebase)
	if err := _Rebaser.contract.UnpackLog(event, "SetRebase", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

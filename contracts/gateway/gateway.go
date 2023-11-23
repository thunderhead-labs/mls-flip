// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package gateway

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

// ISharedSigData is an auto generated low-level Go binding around an user-defined struct.
type ISharedSigData struct {
	Sig            *big.Int
	Nonce          *big.Int
	KTimesGAddress common.Address
}

// IStateChainGatewayRedemption is an auto generated low-level Go binding around an user-defined struct.
type IStateChainGatewayRedemption struct {
	Amount        *big.Int
	RedeemAddress common.Address
	StartTime     *big.Int
	ExpiryTime    *big.Int
	Executor      common.Address
}

// GatewayMetaData contains all meta data concerning the Gateway contract.
var GatewayMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIKeyManager\",\"name\":\"keyManager\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minFunding\",\"type\":\"uint256\"},{\"internalType\":\"uint48\",\"name\":\"redemptionDelay\",\"type\":\"uint48\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"communityGuardDisabled\",\"type\":\"bool\"}],\"name\":\"CommunityGuardDisabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"flip\",\"type\":\"address\"}],\"name\":\"FLIPSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldSupply\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newSupply\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"stateChainBlockNumber\",\"type\":\"uint256\"}],\"name\":\"FlipSupplyUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"nodeID\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"funder\",\"type\":\"address\"}],\"name\":\"Funded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"GovernanceWithdrawal\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldMinFunding\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newMinFunding\",\"type\":\"uint256\"}],\"name\":\"MinFundingChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"nodeID\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"RedemptionExecuted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"nodeID\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"RedemptionExpired\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"nodeID\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"redeemAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"startTime\",\"type\":\"uint48\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"expiryTime\",\"type\":\"uint48\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"executor\",\"type\":\"address\"}],\"name\":\"RedemptionRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"suspended\",\"type\":\"bool\"}],\"name\":\"Suspended\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"keyManager\",\"type\":\"address\"}],\"name\":\"UpdatedKeyManager\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"REDEMPTION_DELAY\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"disableCommunityGuard\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"enableCommunityGuard\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"nodeID\",\"type\":\"bytes32\"}],\"name\":\"executeRedemption\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"nodeID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"fundStateChainAccount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCommunityGuardDisabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCommunityKey\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFLIP\",\"outputs\":[{\"internalType\":\"contractIFLIP\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getGovernor\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getKeyManager\",\"outputs\":[{\"internalType\":\"contractIKeyManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLastSupplyUpdateBlockNumber\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMinimumFunding\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"nodeID\",\"type\":\"bytes32\"}],\"name\":\"getPendingRedemption\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"redeemAddress\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"startTime\",\"type\":\"uint48\"},{\"internalType\":\"uint48\",\"name\":\"expiryTime\",\"type\":\"uint48\"},{\"internalType\":\"address\",\"name\":\"executor\",\"type\":\"address\"}],\"internalType\":\"structIStateChainGateway.Redemption\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSuspendedState\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"govUpdateFlipIssuer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"govWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sig\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"kTimesGAddress\",\"type\":\"address\"}],\"internalType\":\"structIShared.SigData\",\"name\":\"sigData\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"nodeID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"redeemAddress\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"expiryTime\",\"type\":\"uint48\"},{\"internalType\":\"address\",\"name\":\"executor\",\"type\":\"address\"}],\"name\":\"registerRedemption\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"resume\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIFLIP\",\"name\":\"flip\",\"type\":\"address\"}],\"name\":\"setFlip\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newMinFunding\",\"type\":\"uint256\"}],\"name\":\"setMinFunding\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"suspend\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sig\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"kTimesGAddress\",\"type\":\"address\"}],\"internalType\":\"structIShared.SigData\",\"name\":\"sigData\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"newIssuer\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"omitChecks\",\"type\":\"bool\"}],\"name\":\"updateFlipIssuer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sig\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"kTimesGAddress\",\"type\":\"address\"}],\"internalType\":\"structIShared.SigData\",\"name\":\"sigData\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"newTotalSupply\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"stateChainBlockNumber\",\"type\":\"uint256\"}],\"name\":\"updateFlipSupply\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sig\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"kTimesGAddress\",\"type\":\"address\"}],\"internalType\":\"structIShared.SigData\",\"name\":\"sigData\",\"type\":\"tuple\"},{\"internalType\":\"contractIKeyManager\",\"name\":\"keyManager\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"omitChecks\",\"type\":\"bool\"}],\"name\":\"updateKeyManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// GatewayABI is the input ABI used to generate the binding from.
// Deprecated: Use GatewayMetaData.ABI instead.
var GatewayABI = GatewayMetaData.ABI

// Gateway is an auto generated Go binding around an Ethereum contract.
type Gateway struct {
	GatewayCaller     // Read-only binding to the contract
	GatewayTransactor // Write-only binding to the contract
	GatewayFilterer   // Log filterer for contract events
}

// GatewayCaller is an auto generated read-only Go binding around an Ethereum contract.
type GatewayCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// GatewayTransactor is an auto generated write-only Go binding around an Ethereum contract.
type GatewayTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// GatewayFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type GatewayFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// GatewaySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type GatewaySession struct {
	Contract     *Gateway          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// GatewayCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type GatewayCallerSession struct {
	Contract *GatewayCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// GatewayTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type GatewayTransactorSession struct {
	Contract     *GatewayTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// GatewayRaw is an auto generated low-level Go binding around an Ethereum contract.
type GatewayRaw struct {
	Contract *Gateway // Generic contract binding to access the raw methods on
}

// GatewayCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type GatewayCallerRaw struct {
	Contract *GatewayCaller // Generic read-only contract binding to access the raw methods on
}

// GatewayTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type GatewayTransactorRaw struct {
	Contract *GatewayTransactor // Generic write-only contract binding to access the raw methods on
}

// NewGateway creates a new instance of Gateway, bound to a specific deployed contract.
func NewGateway(address common.Address, backend bind.ContractBackend) (*Gateway, error) {
	contract, err := bindGateway(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Gateway{GatewayCaller: GatewayCaller{contract: contract}, GatewayTransactor: GatewayTransactor{contract: contract}, GatewayFilterer: GatewayFilterer{contract: contract}}, nil
}

// NewGatewayCaller creates a new read-only instance of Gateway, bound to a specific deployed contract.
func NewGatewayCaller(address common.Address, caller bind.ContractCaller) (*GatewayCaller, error) {
	contract, err := bindGateway(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &GatewayCaller{contract: contract}, nil
}

// NewGatewayTransactor creates a new write-only instance of Gateway, bound to a specific deployed contract.
func NewGatewayTransactor(address common.Address, transactor bind.ContractTransactor) (*GatewayTransactor, error) {
	contract, err := bindGateway(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &GatewayTransactor{contract: contract}, nil
}

// NewGatewayFilterer creates a new log filterer instance of Gateway, bound to a specific deployed contract.
func NewGatewayFilterer(address common.Address, filterer bind.ContractFilterer) (*GatewayFilterer, error) {
	contract, err := bindGateway(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &GatewayFilterer{contract: contract}, nil
}

// bindGateway binds a generic wrapper to an already deployed contract.
func bindGateway(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := GatewayMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Gateway *GatewayRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Gateway.Contract.GatewayCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Gateway *GatewayRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gateway.Contract.GatewayTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Gateway *GatewayRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Gateway.Contract.GatewayTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Gateway *GatewayCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Gateway.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Gateway *GatewayTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gateway.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Gateway *GatewayTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Gateway.Contract.contract.Transact(opts, method, params...)
}

// REDEMPTIONDELAY is a free data retrieval call binding the contract method 0xe62382c3.
//
// Solidity: function REDEMPTION_DELAY() view returns(uint48)
func (_Gateway *GatewayCaller) REDEMPTIONDELAY(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Gateway.contract.Call(opts, &out, "REDEMPTION_DELAY")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// REDEMPTIONDELAY is a free data retrieval call binding the contract method 0xe62382c3.
//
// Solidity: function REDEMPTION_DELAY() view returns(uint48)
func (_Gateway *GatewaySession) REDEMPTIONDELAY() (*big.Int, error) {
	return _Gateway.Contract.REDEMPTIONDELAY(&_Gateway.CallOpts)
}

// REDEMPTIONDELAY is a free data retrieval call binding the contract method 0xe62382c3.
//
// Solidity: function REDEMPTION_DELAY() view returns(uint48)
func (_Gateway *GatewayCallerSession) REDEMPTIONDELAY() (*big.Int, error) {
	return _Gateway.Contract.REDEMPTIONDELAY(&_Gateway.CallOpts)
}

// GetCommunityGuardDisabled is a free data retrieval call binding the contract method 0x765849b9.
//
// Solidity: function getCommunityGuardDisabled() view returns(bool)
func (_Gateway *GatewayCaller) GetCommunityGuardDisabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Gateway.contract.Call(opts, &out, "getCommunityGuardDisabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetCommunityGuardDisabled is a free data retrieval call binding the contract method 0x765849b9.
//
// Solidity: function getCommunityGuardDisabled() view returns(bool)
func (_Gateway *GatewaySession) GetCommunityGuardDisabled() (bool, error) {
	return _Gateway.Contract.GetCommunityGuardDisabled(&_Gateway.CallOpts)
}

// GetCommunityGuardDisabled is a free data retrieval call binding the contract method 0x765849b9.
//
// Solidity: function getCommunityGuardDisabled() view returns(bool)
func (_Gateway *GatewayCallerSession) GetCommunityGuardDisabled() (bool, error) {
	return _Gateway.Contract.GetCommunityGuardDisabled(&_Gateway.CallOpts)
}

// GetCommunityKey is a free data retrieval call binding the contract method 0x3f87b30f.
//
// Solidity: function getCommunityKey() view returns(address)
func (_Gateway *GatewayCaller) GetCommunityKey(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Gateway.contract.Call(opts, &out, "getCommunityKey")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetCommunityKey is a free data retrieval call binding the contract method 0x3f87b30f.
//
// Solidity: function getCommunityKey() view returns(address)
func (_Gateway *GatewaySession) GetCommunityKey() (common.Address, error) {
	return _Gateway.Contract.GetCommunityKey(&_Gateway.CallOpts)
}

// GetCommunityKey is a free data retrieval call binding the contract method 0x3f87b30f.
//
// Solidity: function getCommunityKey() view returns(address)
func (_Gateway *GatewayCallerSession) GetCommunityKey() (common.Address, error) {
	return _Gateway.Contract.GetCommunityKey(&_Gateway.CallOpts)
}

// GetFLIP is a free data retrieval call binding the contract method 0x1ae8299c.
//
// Solidity: function getFLIP() view returns(address)
func (_Gateway *GatewayCaller) GetFLIP(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Gateway.contract.Call(opts, &out, "getFLIP")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetFLIP is a free data retrieval call binding the contract method 0x1ae8299c.
//
// Solidity: function getFLIP() view returns(address)
func (_Gateway *GatewaySession) GetFLIP() (common.Address, error) {
	return _Gateway.Contract.GetFLIP(&_Gateway.CallOpts)
}

// GetFLIP is a free data retrieval call binding the contract method 0x1ae8299c.
//
// Solidity: function getFLIP() view returns(address)
func (_Gateway *GatewayCallerSession) GetFLIP() (common.Address, error) {
	return _Gateway.Contract.GetFLIP(&_Gateway.CallOpts)
}

// GetGovernor is a free data retrieval call binding the contract method 0x4fc07d75.
//
// Solidity: function getGovernor() view returns(address)
func (_Gateway *GatewayCaller) GetGovernor(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Gateway.contract.Call(opts, &out, "getGovernor")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetGovernor is a free data retrieval call binding the contract method 0x4fc07d75.
//
// Solidity: function getGovernor() view returns(address)
func (_Gateway *GatewaySession) GetGovernor() (common.Address, error) {
	return _Gateway.Contract.GetGovernor(&_Gateway.CallOpts)
}

// GetGovernor is a free data retrieval call binding the contract method 0x4fc07d75.
//
// Solidity: function getGovernor() view returns(address)
func (_Gateway *GatewayCallerSession) GetGovernor() (common.Address, error) {
	return _Gateway.Contract.GetGovernor(&_Gateway.CallOpts)
}

// GetKeyManager is a free data retrieval call binding the contract method 0x4b0cfc00.
//
// Solidity: function getKeyManager() view returns(address)
func (_Gateway *GatewayCaller) GetKeyManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Gateway.contract.Call(opts, &out, "getKeyManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetKeyManager is a free data retrieval call binding the contract method 0x4b0cfc00.
//
// Solidity: function getKeyManager() view returns(address)
func (_Gateway *GatewaySession) GetKeyManager() (common.Address, error) {
	return _Gateway.Contract.GetKeyManager(&_Gateway.CallOpts)
}

// GetKeyManager is a free data retrieval call binding the contract method 0x4b0cfc00.
//
// Solidity: function getKeyManager() view returns(address)
func (_Gateway *GatewayCallerSession) GetKeyManager() (common.Address, error) {
	return _Gateway.Contract.GetKeyManager(&_Gateway.CallOpts)
}

// GetLastSupplyUpdateBlockNumber is a free data retrieval call binding the contract method 0x2351f495.
//
// Solidity: function getLastSupplyUpdateBlockNumber() view returns(uint256)
func (_Gateway *GatewayCaller) GetLastSupplyUpdateBlockNumber(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Gateway.contract.Call(opts, &out, "getLastSupplyUpdateBlockNumber")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLastSupplyUpdateBlockNumber is a free data retrieval call binding the contract method 0x2351f495.
//
// Solidity: function getLastSupplyUpdateBlockNumber() view returns(uint256)
func (_Gateway *GatewaySession) GetLastSupplyUpdateBlockNumber() (*big.Int, error) {
	return _Gateway.Contract.GetLastSupplyUpdateBlockNumber(&_Gateway.CallOpts)
}

// GetLastSupplyUpdateBlockNumber is a free data retrieval call binding the contract method 0x2351f495.
//
// Solidity: function getLastSupplyUpdateBlockNumber() view returns(uint256)
func (_Gateway *GatewayCallerSession) GetLastSupplyUpdateBlockNumber() (*big.Int, error) {
	return _Gateway.Contract.GetLastSupplyUpdateBlockNumber(&_Gateway.CallOpts)
}

// GetMinimumFunding is a free data retrieval call binding the contract method 0x85cac0df.
//
// Solidity: function getMinimumFunding() view returns(uint256)
func (_Gateway *GatewayCaller) GetMinimumFunding(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Gateway.contract.Call(opts, &out, "getMinimumFunding")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMinimumFunding is a free data retrieval call binding the contract method 0x85cac0df.
//
// Solidity: function getMinimumFunding() view returns(uint256)
func (_Gateway *GatewaySession) GetMinimumFunding() (*big.Int, error) {
	return _Gateway.Contract.GetMinimumFunding(&_Gateway.CallOpts)
}

// GetMinimumFunding is a free data retrieval call binding the contract method 0x85cac0df.
//
// Solidity: function getMinimumFunding() view returns(uint256)
func (_Gateway *GatewayCallerSession) GetMinimumFunding() (*big.Int, error) {
	return _Gateway.Contract.GetMinimumFunding(&_Gateway.CallOpts)
}

// GetPendingRedemption is a free data retrieval call binding the contract method 0xab66b98b.
//
// Solidity: function getPendingRedemption(bytes32 nodeID) view returns((uint256,address,uint48,uint48,address))
func (_Gateway *GatewayCaller) GetPendingRedemption(opts *bind.CallOpts, nodeID [32]byte) (IStateChainGatewayRedemption, error) {
	var out []interface{}
	err := _Gateway.contract.Call(opts, &out, "getPendingRedemption", nodeID)

	if err != nil {
		return *new(IStateChainGatewayRedemption), err
	}

	out0 := *abi.ConvertType(out[0], new(IStateChainGatewayRedemption)).(*IStateChainGatewayRedemption)

	return out0, err

}

// GetPendingRedemption is a free data retrieval call binding the contract method 0xab66b98b.
//
// Solidity: function getPendingRedemption(bytes32 nodeID) view returns((uint256,address,uint48,uint48,address))
func (_Gateway *GatewaySession) GetPendingRedemption(nodeID [32]byte) (IStateChainGatewayRedemption, error) {
	return _Gateway.Contract.GetPendingRedemption(&_Gateway.CallOpts, nodeID)
}

// GetPendingRedemption is a free data retrieval call binding the contract method 0xab66b98b.
//
// Solidity: function getPendingRedemption(bytes32 nodeID) view returns((uint256,address,uint48,uint48,address))
func (_Gateway *GatewayCallerSession) GetPendingRedemption(nodeID [32]byte) (IStateChainGatewayRedemption, error) {
	return _Gateway.Contract.GetPendingRedemption(&_Gateway.CallOpts, nodeID)
}

// GetSuspendedState is a free data retrieval call binding the contract method 0x29b74201.
//
// Solidity: function getSuspendedState() view returns(bool)
func (_Gateway *GatewayCaller) GetSuspendedState(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Gateway.contract.Call(opts, &out, "getSuspendedState")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetSuspendedState is a free data retrieval call binding the contract method 0x29b74201.
//
// Solidity: function getSuspendedState() view returns(bool)
func (_Gateway *GatewaySession) GetSuspendedState() (bool, error) {
	return _Gateway.Contract.GetSuspendedState(&_Gateway.CallOpts)
}

// GetSuspendedState is a free data retrieval call binding the contract method 0x29b74201.
//
// Solidity: function getSuspendedState() view returns(bool)
func (_Gateway *GatewayCallerSession) GetSuspendedState() (bool, error) {
	return _Gateway.Contract.GetSuspendedState(&_Gateway.CallOpts)
}

// DisableCommunityGuard is a paid mutator transaction binding the contract method 0xaae9ba43.
//
// Solidity: function disableCommunityGuard() returns()
func (_Gateway *GatewayTransactor) DisableCommunityGuard(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "disableCommunityGuard")
}

// DisableCommunityGuard is a paid mutator transaction binding the contract method 0xaae9ba43.
//
// Solidity: function disableCommunityGuard() returns()
func (_Gateway *GatewaySession) DisableCommunityGuard() (*types.Transaction, error) {
	return _Gateway.Contract.DisableCommunityGuard(&_Gateway.TransactOpts)
}

// DisableCommunityGuard is a paid mutator transaction binding the contract method 0xaae9ba43.
//
// Solidity: function disableCommunityGuard() returns()
func (_Gateway *GatewayTransactorSession) DisableCommunityGuard() (*types.Transaction, error) {
	return _Gateway.Contract.DisableCommunityGuard(&_Gateway.TransactOpts)
}

// EnableCommunityGuard is a paid mutator transaction binding the contract method 0x8d95e559.
//
// Solidity: function enableCommunityGuard() returns()
func (_Gateway *GatewayTransactor) EnableCommunityGuard(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "enableCommunityGuard")
}

// EnableCommunityGuard is a paid mutator transaction binding the contract method 0x8d95e559.
//
// Solidity: function enableCommunityGuard() returns()
func (_Gateway *GatewaySession) EnableCommunityGuard() (*types.Transaction, error) {
	return _Gateway.Contract.EnableCommunityGuard(&_Gateway.TransactOpts)
}

// EnableCommunityGuard is a paid mutator transaction binding the contract method 0x8d95e559.
//
// Solidity: function enableCommunityGuard() returns()
func (_Gateway *GatewayTransactorSession) EnableCommunityGuard() (*types.Transaction, error) {
	return _Gateway.Contract.EnableCommunityGuard(&_Gateway.TransactOpts)
}

// ExecuteRedemption is a paid mutator transaction binding the contract method 0x4e85ba01.
//
// Solidity: function executeRedemption(bytes32 nodeID) returns(address, uint256)
func (_Gateway *GatewayTransactor) ExecuteRedemption(opts *bind.TransactOpts, nodeID [32]byte) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "executeRedemption", nodeID)
}

// ExecuteRedemption is a paid mutator transaction binding the contract method 0x4e85ba01.
//
// Solidity: function executeRedemption(bytes32 nodeID) returns(address, uint256)
func (_Gateway *GatewaySession) ExecuteRedemption(nodeID [32]byte) (*types.Transaction, error) {
	return _Gateway.Contract.ExecuteRedemption(&_Gateway.TransactOpts, nodeID)
}

// ExecuteRedemption is a paid mutator transaction binding the contract method 0x4e85ba01.
//
// Solidity: function executeRedemption(bytes32 nodeID) returns(address, uint256)
func (_Gateway *GatewayTransactorSession) ExecuteRedemption(nodeID [32]byte) (*types.Transaction, error) {
	return _Gateway.Contract.ExecuteRedemption(&_Gateway.TransactOpts, nodeID)
}

// FundStateChainAccount is a paid mutator transaction binding the contract method 0x6055409b.
//
// Solidity: function fundStateChainAccount(bytes32 nodeID, uint256 amount) returns()
func (_Gateway *GatewayTransactor) FundStateChainAccount(opts *bind.TransactOpts, nodeID [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "fundStateChainAccount", nodeID, amount)
}

// FundStateChainAccount is a paid mutator transaction binding the contract method 0x6055409b.
//
// Solidity: function fundStateChainAccount(bytes32 nodeID, uint256 amount) returns()
func (_Gateway *GatewaySession) FundStateChainAccount(nodeID [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _Gateway.Contract.FundStateChainAccount(&_Gateway.TransactOpts, nodeID, amount)
}

// FundStateChainAccount is a paid mutator transaction binding the contract method 0x6055409b.
//
// Solidity: function fundStateChainAccount(bytes32 nodeID, uint256 amount) returns()
func (_Gateway *GatewayTransactorSession) FundStateChainAccount(nodeID [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _Gateway.Contract.FundStateChainAccount(&_Gateway.TransactOpts, nodeID, amount)
}

// GovUpdateFlipIssuer is a paid mutator transaction binding the contract method 0xe9dddb9c.
//
// Solidity: function govUpdateFlipIssuer() returns()
func (_Gateway *GatewayTransactor) GovUpdateFlipIssuer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "govUpdateFlipIssuer")
}

// GovUpdateFlipIssuer is a paid mutator transaction binding the contract method 0xe9dddb9c.
//
// Solidity: function govUpdateFlipIssuer() returns()
func (_Gateway *GatewaySession) GovUpdateFlipIssuer() (*types.Transaction, error) {
	return _Gateway.Contract.GovUpdateFlipIssuer(&_Gateway.TransactOpts)
}

// GovUpdateFlipIssuer is a paid mutator transaction binding the contract method 0xe9dddb9c.
//
// Solidity: function govUpdateFlipIssuer() returns()
func (_Gateway *GatewayTransactorSession) GovUpdateFlipIssuer() (*types.Transaction, error) {
	return _Gateway.Contract.GovUpdateFlipIssuer(&_Gateway.TransactOpts)
}

// GovWithdraw is a paid mutator transaction binding the contract method 0x383d3f70.
//
// Solidity: function govWithdraw() returns()
func (_Gateway *GatewayTransactor) GovWithdraw(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "govWithdraw")
}

// GovWithdraw is a paid mutator transaction binding the contract method 0x383d3f70.
//
// Solidity: function govWithdraw() returns()
func (_Gateway *GatewaySession) GovWithdraw() (*types.Transaction, error) {
	return _Gateway.Contract.GovWithdraw(&_Gateway.TransactOpts)
}

// GovWithdraw is a paid mutator transaction binding the contract method 0x383d3f70.
//
// Solidity: function govWithdraw() returns()
func (_Gateway *GatewayTransactorSession) GovWithdraw() (*types.Transaction, error) {
	return _Gateway.Contract.GovWithdraw(&_Gateway.TransactOpts)
}

// RegisterRedemption is a paid mutator transaction binding the contract method 0x9d9f74bd.
//
// Solidity: function registerRedemption((uint256,uint256,address) sigData, bytes32 nodeID, uint256 amount, address redeemAddress, uint48 expiryTime, address executor) returns()
func (_Gateway *GatewayTransactor) RegisterRedemption(opts *bind.TransactOpts, sigData ISharedSigData, nodeID [32]byte, amount *big.Int, redeemAddress common.Address, expiryTime *big.Int, executor common.Address) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "registerRedemption", sigData, nodeID, amount, redeemAddress, expiryTime, executor)
}

// RegisterRedemption is a paid mutator transaction binding the contract method 0x9d9f74bd.
//
// Solidity: function registerRedemption((uint256,uint256,address) sigData, bytes32 nodeID, uint256 amount, address redeemAddress, uint48 expiryTime, address executor) returns()
func (_Gateway *GatewaySession) RegisterRedemption(sigData ISharedSigData, nodeID [32]byte, amount *big.Int, redeemAddress common.Address, expiryTime *big.Int, executor common.Address) (*types.Transaction, error) {
	return _Gateway.Contract.RegisterRedemption(&_Gateway.TransactOpts, sigData, nodeID, amount, redeemAddress, expiryTime, executor)
}

// RegisterRedemption is a paid mutator transaction binding the contract method 0x9d9f74bd.
//
// Solidity: function registerRedemption((uint256,uint256,address) sigData, bytes32 nodeID, uint256 amount, address redeemAddress, uint48 expiryTime, address executor) returns()
func (_Gateway *GatewayTransactorSession) RegisterRedemption(sigData ISharedSigData, nodeID [32]byte, amount *big.Int, redeemAddress common.Address, expiryTime *big.Int, executor common.Address) (*types.Transaction, error) {
	return _Gateway.Contract.RegisterRedemption(&_Gateway.TransactOpts, sigData, nodeID, amount, redeemAddress, expiryTime, executor)
}

// Resume is a paid mutator transaction binding the contract method 0x046f7da2.
//
// Solidity: function resume() returns()
func (_Gateway *GatewayTransactor) Resume(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "resume")
}

// Resume is a paid mutator transaction binding the contract method 0x046f7da2.
//
// Solidity: function resume() returns()
func (_Gateway *GatewaySession) Resume() (*types.Transaction, error) {
	return _Gateway.Contract.Resume(&_Gateway.TransactOpts)
}

// Resume is a paid mutator transaction binding the contract method 0x046f7da2.
//
// Solidity: function resume() returns()
func (_Gateway *GatewayTransactorSession) Resume() (*types.Transaction, error) {
	return _Gateway.Contract.Resume(&_Gateway.TransactOpts)
}

// SetFlip is a paid mutator transaction binding the contract method 0x47088726.
//
// Solidity: function setFlip(address flip) returns()
func (_Gateway *GatewayTransactor) SetFlip(opts *bind.TransactOpts, flip common.Address) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "setFlip", flip)
}

// SetFlip is a paid mutator transaction binding the contract method 0x47088726.
//
// Solidity: function setFlip(address flip) returns()
func (_Gateway *GatewaySession) SetFlip(flip common.Address) (*types.Transaction, error) {
	return _Gateway.Contract.SetFlip(&_Gateway.TransactOpts, flip)
}

// SetFlip is a paid mutator transaction binding the contract method 0x47088726.
//
// Solidity: function setFlip(address flip) returns()
func (_Gateway *GatewayTransactorSession) SetFlip(flip common.Address) (*types.Transaction, error) {
	return _Gateway.Contract.SetFlip(&_Gateway.TransactOpts, flip)
}

// SetMinFunding is a paid mutator transaction binding the contract method 0xfd4e6847.
//
// Solidity: function setMinFunding(uint256 newMinFunding) returns()
func (_Gateway *GatewayTransactor) SetMinFunding(opts *bind.TransactOpts, newMinFunding *big.Int) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "setMinFunding", newMinFunding)
}

// SetMinFunding is a paid mutator transaction binding the contract method 0xfd4e6847.
//
// Solidity: function setMinFunding(uint256 newMinFunding) returns()
func (_Gateway *GatewaySession) SetMinFunding(newMinFunding *big.Int) (*types.Transaction, error) {
	return _Gateway.Contract.SetMinFunding(&_Gateway.TransactOpts, newMinFunding)
}

// SetMinFunding is a paid mutator transaction binding the contract method 0xfd4e6847.
//
// Solidity: function setMinFunding(uint256 newMinFunding) returns()
func (_Gateway *GatewayTransactorSession) SetMinFunding(newMinFunding *big.Int) (*types.Transaction, error) {
	return _Gateway.Contract.SetMinFunding(&_Gateway.TransactOpts, newMinFunding)
}

// Suspend is a paid mutator transaction binding the contract method 0xe6400bbe.
//
// Solidity: function suspend() returns()
func (_Gateway *GatewayTransactor) Suspend(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "suspend")
}

// Suspend is a paid mutator transaction binding the contract method 0xe6400bbe.
//
// Solidity: function suspend() returns()
func (_Gateway *GatewaySession) Suspend() (*types.Transaction, error) {
	return _Gateway.Contract.Suspend(&_Gateway.TransactOpts)
}

// Suspend is a paid mutator transaction binding the contract method 0xe6400bbe.
//
// Solidity: function suspend() returns()
func (_Gateway *GatewayTransactorSession) Suspend() (*types.Transaction, error) {
	return _Gateway.Contract.Suspend(&_Gateway.TransactOpts)
}

// UpdateFlipIssuer is a paid mutator transaction binding the contract method 0x281e54ce.
//
// Solidity: function updateFlipIssuer((uint256,uint256,address) sigData, address newIssuer, bool omitChecks) returns()
func (_Gateway *GatewayTransactor) UpdateFlipIssuer(opts *bind.TransactOpts, sigData ISharedSigData, newIssuer common.Address, omitChecks bool) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "updateFlipIssuer", sigData, newIssuer, omitChecks)
}

// UpdateFlipIssuer is a paid mutator transaction binding the contract method 0x281e54ce.
//
// Solidity: function updateFlipIssuer((uint256,uint256,address) sigData, address newIssuer, bool omitChecks) returns()
func (_Gateway *GatewaySession) UpdateFlipIssuer(sigData ISharedSigData, newIssuer common.Address, omitChecks bool) (*types.Transaction, error) {
	return _Gateway.Contract.UpdateFlipIssuer(&_Gateway.TransactOpts, sigData, newIssuer, omitChecks)
}

// UpdateFlipIssuer is a paid mutator transaction binding the contract method 0x281e54ce.
//
// Solidity: function updateFlipIssuer((uint256,uint256,address) sigData, address newIssuer, bool omitChecks) returns()
func (_Gateway *GatewayTransactorSession) UpdateFlipIssuer(sigData ISharedSigData, newIssuer common.Address, omitChecks bool) (*types.Transaction, error) {
	return _Gateway.Contract.UpdateFlipIssuer(&_Gateway.TransactOpts, sigData, newIssuer, omitChecks)
}

// UpdateFlipSupply is a paid mutator transaction binding the contract method 0x49276493.
//
// Solidity: function updateFlipSupply((uint256,uint256,address) sigData, uint256 newTotalSupply, uint256 stateChainBlockNumber) returns()
func (_Gateway *GatewayTransactor) UpdateFlipSupply(opts *bind.TransactOpts, sigData ISharedSigData, newTotalSupply *big.Int, stateChainBlockNumber *big.Int) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "updateFlipSupply", sigData, newTotalSupply, stateChainBlockNumber)
}

// UpdateFlipSupply is a paid mutator transaction binding the contract method 0x49276493.
//
// Solidity: function updateFlipSupply((uint256,uint256,address) sigData, uint256 newTotalSupply, uint256 stateChainBlockNumber) returns()
func (_Gateway *GatewaySession) UpdateFlipSupply(sigData ISharedSigData, newTotalSupply *big.Int, stateChainBlockNumber *big.Int) (*types.Transaction, error) {
	return _Gateway.Contract.UpdateFlipSupply(&_Gateway.TransactOpts, sigData, newTotalSupply, stateChainBlockNumber)
}

// UpdateFlipSupply is a paid mutator transaction binding the contract method 0x49276493.
//
// Solidity: function updateFlipSupply((uint256,uint256,address) sigData, uint256 newTotalSupply, uint256 stateChainBlockNumber) returns()
func (_Gateway *GatewayTransactorSession) UpdateFlipSupply(sigData ISharedSigData, newTotalSupply *big.Int, stateChainBlockNumber *big.Int) (*types.Transaction, error) {
	return _Gateway.Contract.UpdateFlipSupply(&_Gateway.TransactOpts, sigData, newTotalSupply, stateChainBlockNumber)
}

// UpdateKeyManager is a paid mutator transaction binding the contract method 0x448cfc85.
//
// Solidity: function updateKeyManager((uint256,uint256,address) sigData, address keyManager, bool omitChecks) returns()
func (_Gateway *GatewayTransactor) UpdateKeyManager(opts *bind.TransactOpts, sigData ISharedSigData, keyManager common.Address, omitChecks bool) (*types.Transaction, error) {
	return _Gateway.contract.Transact(opts, "updateKeyManager", sigData, keyManager, omitChecks)
}

// UpdateKeyManager is a paid mutator transaction binding the contract method 0x448cfc85.
//
// Solidity: function updateKeyManager((uint256,uint256,address) sigData, address keyManager, bool omitChecks) returns()
func (_Gateway *GatewaySession) UpdateKeyManager(sigData ISharedSigData, keyManager common.Address, omitChecks bool) (*types.Transaction, error) {
	return _Gateway.Contract.UpdateKeyManager(&_Gateway.TransactOpts, sigData, keyManager, omitChecks)
}

// UpdateKeyManager is a paid mutator transaction binding the contract method 0x448cfc85.
//
// Solidity: function updateKeyManager((uint256,uint256,address) sigData, address keyManager, bool omitChecks) returns()
func (_Gateway *GatewayTransactorSession) UpdateKeyManager(sigData ISharedSigData, keyManager common.Address, omitChecks bool) (*types.Transaction, error) {
	return _Gateway.Contract.UpdateKeyManager(&_Gateway.TransactOpts, sigData, keyManager, omitChecks)
}

// GatewayCommunityGuardDisabledIterator is returned from FilterCommunityGuardDisabled and is used to iterate over the raw logs and unpacked data for CommunityGuardDisabled events raised by the Gateway contract.
type GatewayCommunityGuardDisabledIterator struct {
	Event *GatewayCommunityGuardDisabled // Event containing the contract specifics and raw log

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
func (it *GatewayCommunityGuardDisabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GatewayCommunityGuardDisabled)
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
		it.Event = new(GatewayCommunityGuardDisabled)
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
func (it *GatewayCommunityGuardDisabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GatewayCommunityGuardDisabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GatewayCommunityGuardDisabled represents a CommunityGuardDisabled event raised by the Gateway contract.
type GatewayCommunityGuardDisabled struct {
	CommunityGuardDisabled bool
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterCommunityGuardDisabled is a free log retrieval operation binding the contract event 0x057c4cb09f128960151f04372028154acda40272f16360154961672989b59bad.
//
// Solidity: event CommunityGuardDisabled(bool communityGuardDisabled)
func (_Gateway *GatewayFilterer) FilterCommunityGuardDisabled(opts *bind.FilterOpts) (*GatewayCommunityGuardDisabledIterator, error) {

	logs, sub, err := _Gateway.contract.FilterLogs(opts, "CommunityGuardDisabled")
	if err != nil {
		return nil, err
	}
	return &GatewayCommunityGuardDisabledIterator{contract: _Gateway.contract, event: "CommunityGuardDisabled", logs: logs, sub: sub}, nil
}

// WatchCommunityGuardDisabled is a free log subscription operation binding the contract event 0x057c4cb09f128960151f04372028154acda40272f16360154961672989b59bad.
//
// Solidity: event CommunityGuardDisabled(bool communityGuardDisabled)
func (_Gateway *GatewayFilterer) WatchCommunityGuardDisabled(opts *bind.WatchOpts, sink chan<- *GatewayCommunityGuardDisabled) (event.Subscription, error) {

	logs, sub, err := _Gateway.contract.WatchLogs(opts, "CommunityGuardDisabled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GatewayCommunityGuardDisabled)
				if err := _Gateway.contract.UnpackLog(event, "CommunityGuardDisabled", log); err != nil {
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

// ParseCommunityGuardDisabled is a log parse operation binding the contract event 0x057c4cb09f128960151f04372028154acda40272f16360154961672989b59bad.
//
// Solidity: event CommunityGuardDisabled(bool communityGuardDisabled)
func (_Gateway *GatewayFilterer) ParseCommunityGuardDisabled(log types.Log) (*GatewayCommunityGuardDisabled, error) {
	event := new(GatewayCommunityGuardDisabled)
	if err := _Gateway.contract.UnpackLog(event, "CommunityGuardDisabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GatewayFLIPSetIterator is returned from FilterFLIPSet and is used to iterate over the raw logs and unpacked data for FLIPSet events raised by the Gateway contract.
type GatewayFLIPSetIterator struct {
	Event *GatewayFLIPSet // Event containing the contract specifics and raw log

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
func (it *GatewayFLIPSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GatewayFLIPSet)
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
		it.Event = new(GatewayFLIPSet)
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
func (it *GatewayFLIPSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GatewayFLIPSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GatewayFLIPSet represents a FLIPSet event raised by the Gateway contract.
type GatewayFLIPSet struct {
	Flip common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterFLIPSet is a free log retrieval operation binding the contract event 0x28a7be5ead6163acf2999fbd7effa68e097435d695eae192ae3121c9b4e50255.
//
// Solidity: event FLIPSet(address flip)
func (_Gateway *GatewayFilterer) FilterFLIPSet(opts *bind.FilterOpts) (*GatewayFLIPSetIterator, error) {

	logs, sub, err := _Gateway.contract.FilterLogs(opts, "FLIPSet")
	if err != nil {
		return nil, err
	}
	return &GatewayFLIPSetIterator{contract: _Gateway.contract, event: "FLIPSet", logs: logs, sub: sub}, nil
}

// WatchFLIPSet is a free log subscription operation binding the contract event 0x28a7be5ead6163acf2999fbd7effa68e097435d695eae192ae3121c9b4e50255.
//
// Solidity: event FLIPSet(address flip)
func (_Gateway *GatewayFilterer) WatchFLIPSet(opts *bind.WatchOpts, sink chan<- *GatewayFLIPSet) (event.Subscription, error) {

	logs, sub, err := _Gateway.contract.WatchLogs(opts, "FLIPSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GatewayFLIPSet)
				if err := _Gateway.contract.UnpackLog(event, "FLIPSet", log); err != nil {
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

// ParseFLIPSet is a log parse operation binding the contract event 0x28a7be5ead6163acf2999fbd7effa68e097435d695eae192ae3121c9b4e50255.
//
// Solidity: event FLIPSet(address flip)
func (_Gateway *GatewayFilterer) ParseFLIPSet(log types.Log) (*GatewayFLIPSet, error) {
	event := new(GatewayFLIPSet)
	if err := _Gateway.contract.UnpackLog(event, "FLIPSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GatewayFlipSupplyUpdatedIterator is returned from FilterFlipSupplyUpdated and is used to iterate over the raw logs and unpacked data for FlipSupplyUpdated events raised by the Gateway contract.
type GatewayFlipSupplyUpdatedIterator struct {
	Event *GatewayFlipSupplyUpdated // Event containing the contract specifics and raw log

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
func (it *GatewayFlipSupplyUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GatewayFlipSupplyUpdated)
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
		it.Event = new(GatewayFlipSupplyUpdated)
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
func (it *GatewayFlipSupplyUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GatewayFlipSupplyUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GatewayFlipSupplyUpdated represents a FlipSupplyUpdated event raised by the Gateway contract.
type GatewayFlipSupplyUpdated struct {
	OldSupply             *big.Int
	NewSupply             *big.Int
	StateChainBlockNumber *big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterFlipSupplyUpdated is a free log retrieval operation binding the contract event 0xff4b7a826623672c6944dc44d809008e2e1105180d110fd63986e841f15eb2ad.
//
// Solidity: event FlipSupplyUpdated(uint256 oldSupply, uint256 newSupply, uint256 stateChainBlockNumber)
func (_Gateway *GatewayFilterer) FilterFlipSupplyUpdated(opts *bind.FilterOpts) (*GatewayFlipSupplyUpdatedIterator, error) {

	logs, sub, err := _Gateway.contract.FilterLogs(opts, "FlipSupplyUpdated")
	if err != nil {
		return nil, err
	}
	return &GatewayFlipSupplyUpdatedIterator{contract: _Gateway.contract, event: "FlipSupplyUpdated", logs: logs, sub: sub}, nil
}

// WatchFlipSupplyUpdated is a free log subscription operation binding the contract event 0xff4b7a826623672c6944dc44d809008e2e1105180d110fd63986e841f15eb2ad.
//
// Solidity: event FlipSupplyUpdated(uint256 oldSupply, uint256 newSupply, uint256 stateChainBlockNumber)
func (_Gateway *GatewayFilterer) WatchFlipSupplyUpdated(opts *bind.WatchOpts, sink chan<- *GatewayFlipSupplyUpdated) (event.Subscription, error) {

	logs, sub, err := _Gateway.contract.WatchLogs(opts, "FlipSupplyUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GatewayFlipSupplyUpdated)
				if err := _Gateway.contract.UnpackLog(event, "FlipSupplyUpdated", log); err != nil {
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

// ParseFlipSupplyUpdated is a log parse operation binding the contract event 0xff4b7a826623672c6944dc44d809008e2e1105180d110fd63986e841f15eb2ad.
//
// Solidity: event FlipSupplyUpdated(uint256 oldSupply, uint256 newSupply, uint256 stateChainBlockNumber)
func (_Gateway *GatewayFilterer) ParseFlipSupplyUpdated(log types.Log) (*GatewayFlipSupplyUpdated, error) {
	event := new(GatewayFlipSupplyUpdated)
	if err := _Gateway.contract.UnpackLog(event, "FlipSupplyUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GatewayFundedIterator is returned from FilterFunded and is used to iterate over the raw logs and unpacked data for Funded events raised by the Gateway contract.
type GatewayFundedIterator struct {
	Event *GatewayFunded // Event containing the contract specifics and raw log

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
func (it *GatewayFundedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GatewayFunded)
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
		it.Event = new(GatewayFunded)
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
func (it *GatewayFundedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GatewayFundedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GatewayFunded represents a Funded event raised by the Gateway contract.
type GatewayFunded struct {
	NodeID [32]byte
	Amount *big.Int
	Funder common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterFunded is a free log retrieval operation binding the contract event 0xc1b5c1b3c1e294059714af16e812402029c9d8bf1d0d89770d3ff069dddc48db.
//
// Solidity: event Funded(bytes32 indexed nodeID, uint256 amount, address funder)
func (_Gateway *GatewayFilterer) FilterFunded(opts *bind.FilterOpts, nodeID [][32]byte) (*GatewayFundedIterator, error) {

	var nodeIDRule []interface{}
	for _, nodeIDItem := range nodeID {
		nodeIDRule = append(nodeIDRule, nodeIDItem)
	}

	logs, sub, err := _Gateway.contract.FilterLogs(opts, "Funded", nodeIDRule)
	if err != nil {
		return nil, err
	}
	return &GatewayFundedIterator{contract: _Gateway.contract, event: "Funded", logs: logs, sub: sub}, nil
}

// WatchFunded is a free log subscription operation binding the contract event 0xc1b5c1b3c1e294059714af16e812402029c9d8bf1d0d89770d3ff069dddc48db.
//
// Solidity: event Funded(bytes32 indexed nodeID, uint256 amount, address funder)
func (_Gateway *GatewayFilterer) WatchFunded(opts *bind.WatchOpts, sink chan<- *GatewayFunded, nodeID [][32]byte) (event.Subscription, error) {

	var nodeIDRule []interface{}
	for _, nodeIDItem := range nodeID {
		nodeIDRule = append(nodeIDRule, nodeIDItem)
	}

	logs, sub, err := _Gateway.contract.WatchLogs(opts, "Funded", nodeIDRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GatewayFunded)
				if err := _Gateway.contract.UnpackLog(event, "Funded", log); err != nil {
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

// ParseFunded is a log parse operation binding the contract event 0xc1b5c1b3c1e294059714af16e812402029c9d8bf1d0d89770d3ff069dddc48db.
//
// Solidity: event Funded(bytes32 indexed nodeID, uint256 amount, address funder)
func (_Gateway *GatewayFilterer) ParseFunded(log types.Log) (*GatewayFunded, error) {
	event := new(GatewayFunded)
	if err := _Gateway.contract.UnpackLog(event, "Funded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GatewayGovernanceWithdrawalIterator is returned from FilterGovernanceWithdrawal and is used to iterate over the raw logs and unpacked data for GovernanceWithdrawal events raised by the Gateway contract.
type GatewayGovernanceWithdrawalIterator struct {
	Event *GatewayGovernanceWithdrawal // Event containing the contract specifics and raw log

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
func (it *GatewayGovernanceWithdrawalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GatewayGovernanceWithdrawal)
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
		it.Event = new(GatewayGovernanceWithdrawal)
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
func (it *GatewayGovernanceWithdrawalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GatewayGovernanceWithdrawalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GatewayGovernanceWithdrawal represents a GovernanceWithdrawal event raised by the Gateway contract.
type GatewayGovernanceWithdrawal struct {
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterGovernanceWithdrawal is a free log retrieval operation binding the contract event 0xfb698a1f0614fe8250cab73f9e958d9eb3aa668918f243f3638dba6da247643d.
//
// Solidity: event GovernanceWithdrawal(address to, uint256 amount)
func (_Gateway *GatewayFilterer) FilterGovernanceWithdrawal(opts *bind.FilterOpts) (*GatewayGovernanceWithdrawalIterator, error) {

	logs, sub, err := _Gateway.contract.FilterLogs(opts, "GovernanceWithdrawal")
	if err != nil {
		return nil, err
	}
	return &GatewayGovernanceWithdrawalIterator{contract: _Gateway.contract, event: "GovernanceWithdrawal", logs: logs, sub: sub}, nil
}

// WatchGovernanceWithdrawal is a free log subscription operation binding the contract event 0xfb698a1f0614fe8250cab73f9e958d9eb3aa668918f243f3638dba6da247643d.
//
// Solidity: event GovernanceWithdrawal(address to, uint256 amount)
func (_Gateway *GatewayFilterer) WatchGovernanceWithdrawal(opts *bind.WatchOpts, sink chan<- *GatewayGovernanceWithdrawal) (event.Subscription, error) {

	logs, sub, err := _Gateway.contract.WatchLogs(opts, "GovernanceWithdrawal")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GatewayGovernanceWithdrawal)
				if err := _Gateway.contract.UnpackLog(event, "GovernanceWithdrawal", log); err != nil {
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

// ParseGovernanceWithdrawal is a log parse operation binding the contract event 0xfb698a1f0614fe8250cab73f9e958d9eb3aa668918f243f3638dba6da247643d.
//
// Solidity: event GovernanceWithdrawal(address to, uint256 amount)
func (_Gateway *GatewayFilterer) ParseGovernanceWithdrawal(log types.Log) (*GatewayGovernanceWithdrawal, error) {
	event := new(GatewayGovernanceWithdrawal)
	if err := _Gateway.contract.UnpackLog(event, "GovernanceWithdrawal", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GatewayMinFundingChangedIterator is returned from FilterMinFundingChanged and is used to iterate over the raw logs and unpacked data for MinFundingChanged events raised by the Gateway contract.
type GatewayMinFundingChangedIterator struct {
	Event *GatewayMinFundingChanged // Event containing the contract specifics and raw log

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
func (it *GatewayMinFundingChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GatewayMinFundingChanged)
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
		it.Event = new(GatewayMinFundingChanged)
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
func (it *GatewayMinFundingChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GatewayMinFundingChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GatewayMinFundingChanged represents a MinFundingChanged event raised by the Gateway contract.
type GatewayMinFundingChanged struct {
	OldMinFunding *big.Int
	NewMinFunding *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterMinFundingChanged is a free log retrieval operation binding the contract event 0x09c1d94393b22192a9e1fc232a9accb31e0c1ad78f42b2f42f9da84e9931d16d.
//
// Solidity: event MinFundingChanged(uint256 oldMinFunding, uint256 newMinFunding)
func (_Gateway *GatewayFilterer) FilterMinFundingChanged(opts *bind.FilterOpts) (*GatewayMinFundingChangedIterator, error) {

	logs, sub, err := _Gateway.contract.FilterLogs(opts, "MinFundingChanged")
	if err != nil {
		return nil, err
	}
	return &GatewayMinFundingChangedIterator{contract: _Gateway.contract, event: "MinFundingChanged", logs: logs, sub: sub}, nil
}

// WatchMinFundingChanged is a free log subscription operation binding the contract event 0x09c1d94393b22192a9e1fc232a9accb31e0c1ad78f42b2f42f9da84e9931d16d.
//
// Solidity: event MinFundingChanged(uint256 oldMinFunding, uint256 newMinFunding)
func (_Gateway *GatewayFilterer) WatchMinFundingChanged(opts *bind.WatchOpts, sink chan<- *GatewayMinFundingChanged) (event.Subscription, error) {

	logs, sub, err := _Gateway.contract.WatchLogs(opts, "MinFundingChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GatewayMinFundingChanged)
				if err := _Gateway.contract.UnpackLog(event, "MinFundingChanged", log); err != nil {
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

// ParseMinFundingChanged is a log parse operation binding the contract event 0x09c1d94393b22192a9e1fc232a9accb31e0c1ad78f42b2f42f9da84e9931d16d.
//
// Solidity: event MinFundingChanged(uint256 oldMinFunding, uint256 newMinFunding)
func (_Gateway *GatewayFilterer) ParseMinFundingChanged(log types.Log) (*GatewayMinFundingChanged, error) {
	event := new(GatewayMinFundingChanged)
	if err := _Gateway.contract.UnpackLog(event, "MinFundingChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GatewayRedemptionExecutedIterator is returned from FilterRedemptionExecuted and is used to iterate over the raw logs and unpacked data for RedemptionExecuted events raised by the Gateway contract.
type GatewayRedemptionExecutedIterator struct {
	Event *GatewayRedemptionExecuted // Event containing the contract specifics and raw log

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
func (it *GatewayRedemptionExecutedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GatewayRedemptionExecuted)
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
		it.Event = new(GatewayRedemptionExecuted)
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
func (it *GatewayRedemptionExecutedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GatewayRedemptionExecutedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GatewayRedemptionExecuted represents a RedemptionExecuted event raised by the Gateway contract.
type GatewayRedemptionExecuted struct {
	NodeID [32]byte
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRedemptionExecuted is a free log retrieval operation binding the contract event 0x2b917410dde505b91c1ee8bf49bc98c4d80f9f6fde62c4aad7743e5c3fcd568f.
//
// Solidity: event RedemptionExecuted(bytes32 indexed nodeID, uint256 amount)
func (_Gateway *GatewayFilterer) FilterRedemptionExecuted(opts *bind.FilterOpts, nodeID [][32]byte) (*GatewayRedemptionExecutedIterator, error) {

	var nodeIDRule []interface{}
	for _, nodeIDItem := range nodeID {
		nodeIDRule = append(nodeIDRule, nodeIDItem)
	}

	logs, sub, err := _Gateway.contract.FilterLogs(opts, "RedemptionExecuted", nodeIDRule)
	if err != nil {
		return nil, err
	}
	return &GatewayRedemptionExecutedIterator{contract: _Gateway.contract, event: "RedemptionExecuted", logs: logs, sub: sub}, nil
}

// WatchRedemptionExecuted is a free log subscription operation binding the contract event 0x2b917410dde505b91c1ee8bf49bc98c4d80f9f6fde62c4aad7743e5c3fcd568f.
//
// Solidity: event RedemptionExecuted(bytes32 indexed nodeID, uint256 amount)
func (_Gateway *GatewayFilterer) WatchRedemptionExecuted(opts *bind.WatchOpts, sink chan<- *GatewayRedemptionExecuted, nodeID [][32]byte) (event.Subscription, error) {

	var nodeIDRule []interface{}
	for _, nodeIDItem := range nodeID {
		nodeIDRule = append(nodeIDRule, nodeIDItem)
	}

	logs, sub, err := _Gateway.contract.WatchLogs(opts, "RedemptionExecuted", nodeIDRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GatewayRedemptionExecuted)
				if err := _Gateway.contract.UnpackLog(event, "RedemptionExecuted", log); err != nil {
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

// ParseRedemptionExecuted is a log parse operation binding the contract event 0x2b917410dde505b91c1ee8bf49bc98c4d80f9f6fde62c4aad7743e5c3fcd568f.
//
// Solidity: event RedemptionExecuted(bytes32 indexed nodeID, uint256 amount)
func (_Gateway *GatewayFilterer) ParseRedemptionExecuted(log types.Log) (*GatewayRedemptionExecuted, error) {
	event := new(GatewayRedemptionExecuted)
	if err := _Gateway.contract.UnpackLog(event, "RedemptionExecuted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GatewayRedemptionExpiredIterator is returned from FilterRedemptionExpired and is used to iterate over the raw logs and unpacked data for RedemptionExpired events raised by the Gateway contract.
type GatewayRedemptionExpiredIterator struct {
	Event *GatewayRedemptionExpired // Event containing the contract specifics and raw log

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
func (it *GatewayRedemptionExpiredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GatewayRedemptionExpired)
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
		it.Event = new(GatewayRedemptionExpired)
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
func (it *GatewayRedemptionExpiredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GatewayRedemptionExpiredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GatewayRedemptionExpired represents a RedemptionExpired event raised by the Gateway contract.
type GatewayRedemptionExpired struct {
	NodeID [32]byte
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRedemptionExpired is a free log retrieval operation binding the contract event 0x2e395ce432fa118cf9b801546bae2c36a87aa9b514af0bec0df46bb534513de5.
//
// Solidity: event RedemptionExpired(bytes32 indexed nodeID, uint256 amount)
func (_Gateway *GatewayFilterer) FilterRedemptionExpired(opts *bind.FilterOpts, nodeID [][32]byte) (*GatewayRedemptionExpiredIterator, error) {

	var nodeIDRule []interface{}
	for _, nodeIDItem := range nodeID {
		nodeIDRule = append(nodeIDRule, nodeIDItem)
	}

	logs, sub, err := _Gateway.contract.FilterLogs(opts, "RedemptionExpired", nodeIDRule)
	if err != nil {
		return nil, err
	}
	return &GatewayRedemptionExpiredIterator{contract: _Gateway.contract, event: "RedemptionExpired", logs: logs, sub: sub}, nil
}

// WatchRedemptionExpired is a free log subscription operation binding the contract event 0x2e395ce432fa118cf9b801546bae2c36a87aa9b514af0bec0df46bb534513de5.
//
// Solidity: event RedemptionExpired(bytes32 indexed nodeID, uint256 amount)
func (_Gateway *GatewayFilterer) WatchRedemptionExpired(opts *bind.WatchOpts, sink chan<- *GatewayRedemptionExpired, nodeID [][32]byte) (event.Subscription, error) {

	var nodeIDRule []interface{}
	for _, nodeIDItem := range nodeID {
		nodeIDRule = append(nodeIDRule, nodeIDItem)
	}

	logs, sub, err := _Gateway.contract.WatchLogs(opts, "RedemptionExpired", nodeIDRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GatewayRedemptionExpired)
				if err := _Gateway.contract.UnpackLog(event, "RedemptionExpired", log); err != nil {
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

// ParseRedemptionExpired is a log parse operation binding the contract event 0x2e395ce432fa118cf9b801546bae2c36a87aa9b514af0bec0df46bb534513de5.
//
// Solidity: event RedemptionExpired(bytes32 indexed nodeID, uint256 amount)
func (_Gateway *GatewayFilterer) ParseRedemptionExpired(log types.Log) (*GatewayRedemptionExpired, error) {
	event := new(GatewayRedemptionExpired)
	if err := _Gateway.contract.UnpackLog(event, "RedemptionExpired", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GatewayRedemptionRegisteredIterator is returned from FilterRedemptionRegistered and is used to iterate over the raw logs and unpacked data for RedemptionRegistered events raised by the Gateway contract.
type GatewayRedemptionRegisteredIterator struct {
	Event *GatewayRedemptionRegistered // Event containing the contract specifics and raw log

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
func (it *GatewayRedemptionRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GatewayRedemptionRegistered)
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
		it.Event = new(GatewayRedemptionRegistered)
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
func (it *GatewayRedemptionRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GatewayRedemptionRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GatewayRedemptionRegistered represents a RedemptionRegistered event raised by the Gateway contract.
type GatewayRedemptionRegistered struct {
	NodeID        [32]byte
	Amount        *big.Int
	RedeemAddress common.Address
	StartTime     *big.Int
	ExpiryTime    *big.Int
	Executor      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRedemptionRegistered is a free log retrieval operation binding the contract event 0x00595d7bd66cc5e1bac8c1f380818b52987790a5b3b3cbc753a7945469be2cd8.
//
// Solidity: event RedemptionRegistered(bytes32 indexed nodeID, uint256 amount, address indexed redeemAddress, uint48 startTime, uint48 expiryTime, address executor)
func (_Gateway *GatewayFilterer) FilterRedemptionRegistered(opts *bind.FilterOpts, nodeID [][32]byte, redeemAddress []common.Address) (*GatewayRedemptionRegisteredIterator, error) {

	var nodeIDRule []interface{}
	for _, nodeIDItem := range nodeID {
		nodeIDRule = append(nodeIDRule, nodeIDItem)
	}

	var redeemAddressRule []interface{}
	for _, redeemAddressItem := range redeemAddress {
		redeemAddressRule = append(redeemAddressRule, redeemAddressItem)
	}

	logs, sub, err := _Gateway.contract.FilterLogs(opts, "RedemptionRegistered", nodeIDRule, redeemAddressRule)
	if err != nil {
		return nil, err
	}
	return &GatewayRedemptionRegisteredIterator{contract: _Gateway.contract, event: "RedemptionRegistered", logs: logs, sub: sub}, nil
}

// WatchRedemptionRegistered is a free log subscription operation binding the contract event 0x00595d7bd66cc5e1bac8c1f380818b52987790a5b3b3cbc753a7945469be2cd8.
//
// Solidity: event RedemptionRegistered(bytes32 indexed nodeID, uint256 amount, address indexed redeemAddress, uint48 startTime, uint48 expiryTime, address executor)
func (_Gateway *GatewayFilterer) WatchRedemptionRegistered(opts *bind.WatchOpts, sink chan<- *GatewayRedemptionRegistered, nodeID [][32]byte, redeemAddress []common.Address) (event.Subscription, error) {

	var nodeIDRule []interface{}
	for _, nodeIDItem := range nodeID {
		nodeIDRule = append(nodeIDRule, nodeIDItem)
	}

	var redeemAddressRule []interface{}
	for _, redeemAddressItem := range redeemAddress {
		redeemAddressRule = append(redeemAddressRule, redeemAddressItem)
	}

	logs, sub, err := _Gateway.contract.WatchLogs(opts, "RedemptionRegistered", nodeIDRule, redeemAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GatewayRedemptionRegistered)
				if err := _Gateway.contract.UnpackLog(event, "RedemptionRegistered", log); err != nil {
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

// ParseRedemptionRegistered is a log parse operation binding the contract event 0x00595d7bd66cc5e1bac8c1f380818b52987790a5b3b3cbc753a7945469be2cd8.
//
// Solidity: event RedemptionRegistered(bytes32 indexed nodeID, uint256 amount, address indexed redeemAddress, uint48 startTime, uint48 expiryTime, address executor)
func (_Gateway *GatewayFilterer) ParseRedemptionRegistered(log types.Log) (*GatewayRedemptionRegistered, error) {
	event := new(GatewayRedemptionRegistered)
	if err := _Gateway.contract.UnpackLog(event, "RedemptionRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GatewaySuspendedIterator is returned from FilterSuspended and is used to iterate over the raw logs and unpacked data for Suspended events raised by the Gateway contract.
type GatewaySuspendedIterator struct {
	Event *GatewaySuspended // Event containing the contract specifics and raw log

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
func (it *GatewaySuspendedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GatewaySuspended)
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
		it.Event = new(GatewaySuspended)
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
func (it *GatewaySuspendedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GatewaySuspendedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GatewaySuspended represents a Suspended event raised by the Gateway contract.
type GatewaySuspended struct {
	Suspended bool
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSuspended is a free log retrieval operation binding the contract event 0x58e6c20b68c19f4d8dbc6206267af40b288342464b433205bb41e5b65c4016da.
//
// Solidity: event Suspended(bool suspended)
func (_Gateway *GatewayFilterer) FilterSuspended(opts *bind.FilterOpts) (*GatewaySuspendedIterator, error) {

	logs, sub, err := _Gateway.contract.FilterLogs(opts, "Suspended")
	if err != nil {
		return nil, err
	}
	return &GatewaySuspendedIterator{contract: _Gateway.contract, event: "Suspended", logs: logs, sub: sub}, nil
}

// WatchSuspended is a free log subscription operation binding the contract event 0x58e6c20b68c19f4d8dbc6206267af40b288342464b433205bb41e5b65c4016da.
//
// Solidity: event Suspended(bool suspended)
func (_Gateway *GatewayFilterer) WatchSuspended(opts *bind.WatchOpts, sink chan<- *GatewaySuspended) (event.Subscription, error) {

	logs, sub, err := _Gateway.contract.WatchLogs(opts, "Suspended")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GatewaySuspended)
				if err := _Gateway.contract.UnpackLog(event, "Suspended", log); err != nil {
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

// ParseSuspended is a log parse operation binding the contract event 0x58e6c20b68c19f4d8dbc6206267af40b288342464b433205bb41e5b65c4016da.
//
// Solidity: event Suspended(bool suspended)
func (_Gateway *GatewayFilterer) ParseSuspended(log types.Log) (*GatewaySuspended, error) {
	event := new(GatewaySuspended)
	if err := _Gateway.contract.UnpackLog(event, "Suspended", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GatewayUpdatedKeyManagerIterator is returned from FilterUpdatedKeyManager and is used to iterate over the raw logs and unpacked data for UpdatedKeyManager events raised by the Gateway contract.
type GatewayUpdatedKeyManagerIterator struct {
	Event *GatewayUpdatedKeyManager // Event containing the contract specifics and raw log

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
func (it *GatewayUpdatedKeyManagerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GatewayUpdatedKeyManager)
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
		it.Event = new(GatewayUpdatedKeyManager)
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
func (it *GatewayUpdatedKeyManagerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GatewayUpdatedKeyManagerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GatewayUpdatedKeyManager represents a UpdatedKeyManager event raised by the Gateway contract.
type GatewayUpdatedKeyManager struct {
	KeyManager common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterUpdatedKeyManager is a free log retrieval operation binding the contract event 0xd18040e514983d65f088430e69091aea9bf07feaed3696a3faac1ccc34b5e3bc.
//
// Solidity: event UpdatedKeyManager(address keyManager)
func (_Gateway *GatewayFilterer) FilterUpdatedKeyManager(opts *bind.FilterOpts) (*GatewayUpdatedKeyManagerIterator, error) {

	logs, sub, err := _Gateway.contract.FilterLogs(opts, "UpdatedKeyManager")
	if err != nil {
		return nil, err
	}
	return &GatewayUpdatedKeyManagerIterator{contract: _Gateway.contract, event: "UpdatedKeyManager", logs: logs, sub: sub}, nil
}

// WatchUpdatedKeyManager is a free log subscription operation binding the contract event 0xd18040e514983d65f088430e69091aea9bf07feaed3696a3faac1ccc34b5e3bc.
//
// Solidity: event UpdatedKeyManager(address keyManager)
func (_Gateway *GatewayFilterer) WatchUpdatedKeyManager(opts *bind.WatchOpts, sink chan<- *GatewayUpdatedKeyManager) (event.Subscription, error) {

	logs, sub, err := _Gateway.contract.WatchLogs(opts, "UpdatedKeyManager")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GatewayUpdatedKeyManager)
				if err := _Gateway.contract.UnpackLog(event, "UpdatedKeyManager", log); err != nil {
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

// ParseUpdatedKeyManager is a log parse operation binding the contract event 0xd18040e514983d65f088430e69091aea9bf07feaed3696a3faac1ccc34b5e3bc.
//
// Solidity: event UpdatedKeyManager(address keyManager)
func (_Gateway *GatewayFilterer) ParseUpdatedKeyManager(log types.Log) (*GatewayUpdatedKeyManager, error) {
	event := new(GatewayUpdatedKeyManager)
	if err := _Gateway.contract.UnpackLog(event, "UpdatedKeyManager", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

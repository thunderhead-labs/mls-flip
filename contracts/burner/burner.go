// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package burner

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

// Burnerburn is an auto generated low-level Go binding around an user-defined struct.
type Burnerburn struct {
	User      common.Address
	Amount    *big.Int
	Completed bool
}

// BurnerMetaData contains all meta data concerning the Burner contract.
var BurnerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"stflip_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"gov_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"flip_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"burn_id\",\"type\":\"uint256\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldGov\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newGov\",\"type\":\"address\"}],\"name\":\"NewGov\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldPendingGov\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newPendingGov\",\"type\":\"address\"}],\"name\":\"NewPendingGov\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"_acceptGov\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pendingGov_\",\"type\":\"address\"}],\"name\":\"_setPendingGov\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"balance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"burns\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"completed\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"emergencyWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"flip\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAllBurns\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"completed\",\"type\":\"bool\"}],\"internalType\":\"structBurner.burn_[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"getBurns\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"completed\",\"type\":\"bool\"}],\"internalType\":\"structBurner.burn_[]\",\"name\":\"\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"bool[]\",\"name\":\"\",\"type\":\"bool[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gov\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"govWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingGov\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"burn_id\",\"type\":\"uint256\"}],\"name\":\"redeem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"burn_id\",\"type\":\"uint256\"}],\"name\":\"redeemable\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reedemed\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stflip\",\"outputs\":[{\"internalType\":\"contractstFlip\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"a\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"b\",\"type\":\"uint256\"}],\"name\":\"subtract\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"sums\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalPendingBurns\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x6080604052600060025560006003553480156200001b57600080fd5b506040516200252c3803806200252c833981810160405281019062000041919062000221565b82600660006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550816000806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555080600760006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555060046040518060600160405280600073ffffffffffffffffffffffffffffffffffffffff1681526020016000815260200160011515815250908060018154018082558091505060019003906000526020600020906003020160009091909190915060008201518160000160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055506020820151816001015560408201518160020160006101000a81548160ff0219169083151502179055505050600560009080600181540180825580915050600190039060005260206000200160009091909190915055505050620002d0565b6000815190506200021b81620002b6565b92915050565b6000806000606084860312156200023d576200023c620002b1565b5b60006200024d868287016200020a565b935050602062000260868287016200020a565b925050604062000273868287016200020a565b9150509250925092565b60006200028a8262000291565b9050919050565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b600080fd5b620002c1816200027d565b8114620002cd57600080fd5b50565b61224c80620002e06000396000f3fe608060405234801561001057600080fd5b506004361061012c5760003560e01c80635fc63102116100ad578063b6b55f2511610071578063b6b55f2514610349578063cde4efa914610365578063da88c1ee14610383578063db006a75146103a1578063f025b209146103bd5761012c565b80635fc631021461028f57806373f03dff146102ad578063825a926f146102c9578063a86eb292146102f9578063b69ef8a81461032b5761012c565b806325240810116100f457806325240810146101eb5780632f940c70146102095780633ef5e4451461022557806342966c68146102555780634bda2e20146102855761012c565b8063039fa5de1461013157806303b41f741461016357806307ceeee41461018157806312d43a511461019d5780631f564a45146101bb575b600080fd5b61014b60048036038101906101469190611846565b6103db565b60405161015a93929190611cf2565b60405180910390f35b61016b6106a5565b6040516101789190611cd0565b60405180910390f35b61019b600480360381019061019691906118a0565b61077f565b005b6101a56108a5565b6040516101b29190611bf5565b60405180910390f35b6101d560048036038101906101d091906118a0565b6108c9565b6040516101e29190611e0f565b60405180910390f35b6101f36108ed565b6040516102009190611bf5565b60405180910390f35b610223600480360381019061021e91906118cd565b610913565b005b61023f600480360381019061023a919061190d565b6109fd565b60405161024c9190611e0f565b60405180910390f35b61026f600480360381019061026a91906118a0565b610a1c565b60405161027c9190611e0f565b60405180910390f35b61028d610d1f565b005b610297610ed5565b6040516102a49190611e0f565b60405180910390f35b6102c760048036038101906102c29190611846565b610f72565b005b6102e360048036038101906102de91906118a0565b61106f565b6040516102f09190611d3e565b60405180910390f35b610313600480360381019061030e91906118a0565b6110f9565b60405161032293929190611c99565b60405180910390f35b610333611160565b6040516103409190611e0f565b60405180910390f35b610363600480360381019061035e91906118a0565b611166565b005b61036d61128e565b60405161037a9190611d59565b60405180910390f35b61038b6112b4565b6040516103989190611e0f565b60405180910390f35b6103bb60048036038101906103b691906118a0565b6112ba565b005b6103c56115aa565b6040516103d29190611d74565b60405180910390f35b606080606060006103eb856115d0565b90506000815167ffffffffffffffff81111561040a576104096120f9565b5b60405190808252806020026020018201604052801561044357816020015b6104306117ce565b8152602001906001900390816104285790505b5090506000825167ffffffffffffffff811115610463576104626120f9565b5b6040519080825280602002602001820160405280156104915781602001602082028036833780820191505090505b50905060005b83518110156106915760048482815181106104b5576104b46120ca565b5b6020026020010151815481106104ce576104cd6120ca565b5b90600052602060002090600302016040518060600160405290816000820160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001600182015481526020016002820160009054906101000a900460ff161515151581525050838281518110610575576105746120ca565b5b6020026020010181905250600015156004858381518110610599576105986120ca565b5b6020026020010151815481106105b2576105b16120ca565b5b906000526020600020906003020160020160009054906101000a900460ff161515148015610625575060025461062260058684815181106105f6576105f56120ca565b5b60200260200101518154811061060f5761060e6120ca565b5b90600052602060002001546003546109fd565b11155b1561065657600182828151811061063f5761063e6120ca565b5b60200260200101901515908115158152505061067e565b600082828151811061066b5761066a6120ca565b5b6020026020010190151590811515815250505b808061068990612052565b915050610497565b508183829550955095505050509193909250565b60606004805480602002602001604051908101604052809291908181526020016000905b8282101561077657838290600052602060002090600302016040518060600160405290816000820160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001600182015481526020016002820160009054906101000a900460ff161515151581525050815260200190600101906106c9565b50505050905090565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146107d757600080fd5b600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663a9059cbb33836040518363ffffffff1660e01b8152600401610834929190611c70565b602060405180830381600087803b15801561084e57600080fd5b505af1158015610862573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906108869190611873565b5061089c816002546117a290919063ffffffff16565b60028190555050565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600581815481106108d957600080fd5b906000526020600020016000915090505481565b600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461096b57600080fd5b8073ffffffffffffffffffffffffffffffffffffffff1663a9059cbb33846040518363ffffffff1660e01b81526004016109a6929190611c70565b602060405180830381600087803b1580156109c057600080fd5b505af11580156109d4573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906109f89190611873565b505050565b600081831015610a105760009050610a16565b81830390505b92915050565b6000600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff166323b872dd3330856040518463ffffffff1660e01b8152600401610a7d93929190611c39565b602060405180830381600087803b158015610a9757600080fd5b505af1158015610aab573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610acf9190611873565b50600460405180606001604052803373ffffffffffffffffffffffffffffffffffffffff16815260200184815260200160001515815250908060018154018082558091505060019003906000526020600020906003020160009091909190915060008201518160000160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055506020820151816001015560408201518160020160006101000a81548160ff02191690831515021790555050506005610be660056001600580549050610bbb9190611f8e565b81548110610bcc57610bcb6120ca565b5b9060005260206000200154846117b890919063ffffffff16565b9080600181540180825580915050600190039060005260206000200160009091909190915055600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663fcd3533c83306040518363ffffffff1660e01b8152600401610c69929190611e2a565b602060405180830381600087803b158015610c8357600080fd5b505af1158015610c97573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610cbb9190611873565b507f410c5c259085cde81fedf70c1aa308ec839373c26e9b7ada6560a2aca0254eb6826001600480549050610cf09190611f8e565b604051610cfe929190611e53565b60405180910390a16001600480549050610d189190611f8e565b9050919050565b600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610daf576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610da690611dcf565b60405180910390fd5b60008060009054906101000a900473ffffffffffffffffffffffffffffffffffffffff169050600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff166000806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055506000600160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d55238160008054906101000a900473ffffffffffffffffffffffffffffffffffffffff16604051610eca929190611c10565b60405180910390a150565b6000806000905060005b600480549050811015610f6a5760048181548110610f0057610eff6120ca565b5b906000526020600020906003020160020160009054906101000a900460ff16610f575760048181548110610f3757610f366120ca565b5b90600052602060002090600302016001015482610f549190611f38565b91505b8080610f6290612052565b915050610edf565b508091505090565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610fca57600080fd5b6000600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905081600160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e8183604051611063929190611c10565b60405180910390a15050565b600080151560048381548110611088576110876120ca565b5b906000526020600020906003020160020160009054906101000a900460ff1615151480156110e157506002546110de600584815481106110cb576110ca6120ca565b5b90600052602060002001546003546109fd565b11155b156110ef57600190506110f4565b600090505b919050565b6004818154811061110957600080fd5b90600052602060002090600302016000915090508060000160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff16908060010154908060020160009054906101000a900460ff16905083565b60025481565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146111be57600080fd5b600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff166323b872dd3330846040518463ffffffff1660e01b815260040161121d93929190611c39565b602060405180830381600087803b15801561123757600080fd5b505af115801561124b573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061126f9190611873565b50611285816002546117b890919063ffffffff16565b60028190555050565b600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b60035481565b3373ffffffffffffffffffffffffffffffffffffffff16600482815481106112e5576112e46120ca565b5b906000526020600020906003020160000160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff161461136d576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161136490611d8f565b60405180910390fd5b6000151560048281548110611385576113846120ca565b5b906000526020600020906003020160020160009054906101000a900460ff161515146113e6576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016113dd90611daf565b60405180910390fd5b60025461141360058381548110611400576113ff6120ca565b5b90600052602060002001546003546109fd565b1115611454576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161144b90611def565b60405180910390fd5b600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663a9059cbb33600484815481106114a7576114a66120ca565b5b9060005260206000209060030201600101546040518363ffffffff1660e01b81526004016114d6929190611c70565b602060405180830381600087803b1580156114f057600080fd5b505af1158015611504573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906115289190611873565b5060016004828154811061153f5761153e6120ca565b5b906000526020600020906003020160020160006101000a81548160ff0219169083151502179055506115a16004828154811061157e5761157d6120ca565b5b9060005260206000209060030201600101546003546117b890919063ffffffff16565b60038190555050565b600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6060600060048054905067ffffffffffffffff8111156115f3576115f26120f9565b5b6040519080825280602002602001820160405280156116215781602001602082028036833780820191505090505b5090506000805b6004805490508110156116f0578473ffffffffffffffffffffffffffffffffffffffff16600482815481106116605761165f6120ca565b5b906000526020600020906003020160000160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1614156116dd57808383815181106116c2576116c16120ca565b5b60200260200101818152505081806116d990612052565b9250505b80806116e890612052565b915050611628565b5060008167ffffffffffffffff81111561170d5761170c6120f9565b5b60405190808252806020026020018201604052801561173b5781602001602082028036833780820191505090505b50905060005b828110156117965783818151811061175c5761175b6120ca565b5b6020026020010151828281518110611777576117766120ca565b5b602002602001018181525050808061178e90612052565b915050611741565b50809350505050919050565b600081836117b09190611f8e565b905092915050565b600081836117c69190611f38565b905092915050565b6040518060600160405280600073ffffffffffffffffffffffffffffffffffffffff168152602001600081526020016000151581525090565b600081359050611816816121d1565b92915050565b60008151905061182b816121e8565b92915050565b600081359050611840816121ff565b92915050565b60006020828403121561185c5761185b612128565b5b600061186a84828501611807565b91505092915050565b60006020828403121561188957611888612128565b5b60006118978482850161181c565b91505092915050565b6000602082840312156118b6576118b5612128565b5b60006118c484828501611831565b91505092915050565b600080604083850312156118e4576118e3612128565b5b60006118f285828601611831565b925050602061190385828601611807565b9150509250929050565b6000806040838503121561192457611923612128565b5b600061193285828601611831565b925050602061194385828601611831565b9150509250929050565b60006119598383611acd565b60208301905092915050565b60006119718383611b95565b60608301905092915050565b60006119898383611bd7565b60208301905092915050565b61199e81611fc2565b82525050565b6119ad81611fc2565b82525050565b60006119be82611eac565b6119c88185611ef4565b93506119d383611e7c565b8060005b83811015611a045781516119eb888261194d565b97506119f683611ecd565b9250506001810190506119d7565b5085935050505092915050565b6000611a1c82611eb7565b611a268185611f05565b9350611a3183611e8c565b8060005b83811015611a62578151611a498882611965565b9750611a5483611eda565b925050600181019050611a35565b5085935050505092915050565b6000611a7a82611ec2565b611a848185611f16565b9350611a8f83611e9c565b8060005b83811015611ac0578151611aa7888261197d565b9750611ab283611ee7565b925050600181019050611a93565b5085935050505092915050565b611ad681611fd4565b82525050565b611ae581611fd4565b82525050565b611af48161200a565b82525050565b611b038161201c565b82525050565b6000611b16600583611f27565b9150611b218261212d565b602082019050919050565b6000611b39600983611f27565b9150611b4482612156565b602082019050919050565b6000611b5c600883611f27565b9150611b678261217f565b602082019050919050565b6000611b7f601483611f27565b9150611b8a826121a8565b602082019050919050565b606082016000820151611bab6000850182611995565b506020820151611bbe6020850182611bd7565b506040820151611bd16040850182611acd565b50505050565b611be081612000565b82525050565b611bef81612000565b82525050565b6000602082019050611c0a60008301846119a4565b92915050565b6000604082019050611c2560008301856119a4565b611c3260208301846119a4565b9392505050565b6000606082019050611c4e60008301866119a4565b611c5b60208301856119a4565b611c686040830184611be6565b949350505050565b6000604082019050611c8560008301856119a4565b611c926020830184611be6565b9392505050565b6000606082019050611cae60008301866119a4565b611cbb6020830185611be6565b611cc86040830184611adc565b949350505050565b60006020820190508181036000830152611cea8184611a11565b905092915050565b60006060820190508181036000830152611d0c8186611a11565b90508181036020830152611d208185611a6f565b90508181036040830152611d3481846119b3565b9050949350505050565b6000602082019050611d536000830184611adc565b92915050565b6000602082019050611d6e6000830184611aeb565b92915050565b6000602082019050611d896000830184611afa565b92915050565b60006020820190508181036000830152611da881611b09565b9050919050565b60006020820190508181036000830152611dc881611b2c565b9050919050565b60006020820190508181036000830152611de881611b4f565b9050919050565b60006020820190508181036000830152611e0881611b72565b9050919050565b6000602082019050611e246000830184611be6565b92915050565b6000604082019050611e3f6000830185611be6565b611e4c60208301846119a4565b9392505050565b6000604082019050611e686000830185611be6565b611e756020830184611be6565b9392505050565b6000819050602082019050919050565b6000819050602082019050919050565b6000819050602082019050919050565b600081519050919050565b600081519050919050565b600081519050919050565b6000602082019050919050565b6000602082019050919050565b6000602082019050919050565b600082825260208201905092915050565b600082825260208201905092915050565b600082825260208201905092915050565b600082825260208201905092915050565b6000611f4382612000565b9150611f4e83612000565b9250827fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff03821115611f8357611f8261209b565b5b828201905092915050565b6000611f9982612000565b9150611fa483612000565b925082821015611fb757611fb661209b565b5b828203905092915050565b6000611fcd82611fe0565b9050919050565b60008115159050919050565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b6000819050919050565b60006120158261202e565b9050919050565b60006120278261202e565b9050919050565b600061203982612040565b9050919050565b600061204b82611fe0565b9050919050565b600061205d82612000565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8214156120905761208f61209b565b5b600182019050919050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b600080fd5b7f2175736572000000000000000000000000000000000000000000000000000000600082015250565b7f636f6d706c657465640000000000000000000000000000000000000000000000600082015250565b7f2170656e64696e67000000000000000000000000000000000000000000000000600082015250565b7f696e73756666696369656e742062616c616e6365000000000000000000000000600082015250565b6121da81611fc2565b81146121e557600080fd5b50565b6121f181611fd4565b81146121fc57600080fd5b50565b61220881612000565b811461221357600080fd5b5056fea264697066735822122044343f7696d3814edbd93b286fbf84930dc831f5c8ff91ac2ef07bacb95ade7864736f6c63430008070033",
}

// BurnerABI is the input ABI used to generate the binding from.
// Deprecated: Use BurnerMetaData.ABI instead.
var BurnerABI = BurnerMetaData.ABI

// BurnerBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use BurnerMetaData.Bin instead.
var BurnerBin = BurnerMetaData.Bin

// DeployBurner deploys a new Ethereum contract, binding an instance of Burner to it.
func DeployBurner(auth *bind.TransactOpts, backend bind.ContractBackend, stflip_ common.Address, gov_ common.Address, flip_ common.Address) (common.Address, *types.Transaction, *Burner, error) {
	parsed, err := BurnerMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(BurnerBin), backend, stflip_, gov_, flip_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Burner{BurnerCaller: BurnerCaller{contract: contract}, BurnerTransactor: BurnerTransactor{contract: contract}, BurnerFilterer: BurnerFilterer{contract: contract}}, nil
}

// Burner is an auto generated Go binding around an Ethereum contract.
type Burner struct {
	BurnerCaller     // Read-only binding to the contract
	BurnerTransactor // Write-only binding to the contract
	BurnerFilterer   // Log filterer for contract events
}

// BurnerCaller is an auto generated read-only Go binding around an Ethereum contract.
type BurnerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BurnerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BurnerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BurnerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BurnerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BurnerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BurnerSession struct {
	Contract     *Burner           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// BurnerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BurnerCallerSession struct {
	Contract *BurnerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// BurnerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BurnerTransactorSession struct {
	Contract     *BurnerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// BurnerRaw is an auto generated low-level Go binding around an Ethereum contract.
type BurnerRaw struct {
	Contract *Burner // Generic contract binding to access the raw methods on
}

// BurnerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BurnerCallerRaw struct {
	Contract *BurnerCaller // Generic read-only contract binding to access the raw methods on
}

// BurnerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BurnerTransactorRaw struct {
	Contract *BurnerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBurner creates a new instance of Burner, bound to a specific deployed contract.
func NewBurner(address common.Address, backend bind.ContractBackend) (*Burner, error) {
	contract, err := bindBurner(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Burner{BurnerCaller: BurnerCaller{contract: contract}, BurnerTransactor: BurnerTransactor{contract: contract}, BurnerFilterer: BurnerFilterer{contract: contract}}, nil
}

// NewBurnerCaller creates a new read-only instance of Burner, bound to a specific deployed contract.
func NewBurnerCaller(address common.Address, caller bind.ContractCaller) (*BurnerCaller, error) {
	contract, err := bindBurner(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BurnerCaller{contract: contract}, nil
}

// NewBurnerTransactor creates a new write-only instance of Burner, bound to a specific deployed contract.
func NewBurnerTransactor(address common.Address, transactor bind.ContractTransactor) (*BurnerTransactor, error) {
	contract, err := bindBurner(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BurnerTransactor{contract: contract}, nil
}

// NewBurnerFilterer creates a new log filterer instance of Burner, bound to a specific deployed contract.
func NewBurnerFilterer(address common.Address, filterer bind.ContractFilterer) (*BurnerFilterer, error) {
	contract, err := bindBurner(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BurnerFilterer{contract: contract}, nil
}

// bindBurner binds a generic wrapper to an already deployed contract.
func bindBurner(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BurnerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Burner *BurnerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Burner.Contract.BurnerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Burner *BurnerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Burner.Contract.BurnerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Burner *BurnerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Burner.Contract.BurnerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Burner *BurnerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Burner.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Burner *BurnerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Burner.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Burner *BurnerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Burner.Contract.contract.Transact(opts, method, params...)
}

// Balance is a free data retrieval call binding the contract method 0xb69ef8a8.
//
// Solidity: function balance() view returns(uint256)
func (_Burner *BurnerCaller) Balance(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "balance")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Balance is a free data retrieval call binding the contract method 0xb69ef8a8.
//
// Solidity: function balance() view returns(uint256)
func (_Burner *BurnerSession) Balance() (*big.Int, error) {
	return _Burner.Contract.Balance(&_Burner.CallOpts)
}

// Balance is a free data retrieval call binding the contract method 0xb69ef8a8.
//
// Solidity: function balance() view returns(uint256)
func (_Burner *BurnerCallerSession) Balance() (*big.Int, error) {
	return _Burner.Contract.Balance(&_Burner.CallOpts)
}

// Burns is a free data retrieval call binding the contract method 0xa86eb292.
//
// Solidity: function burns(uint256 ) view returns(address user, uint256 amount, bool completed)
func (_Burner *BurnerCaller) Burns(opts *bind.CallOpts, arg0 *big.Int) (struct {
	User      common.Address
	Amount    *big.Int
	Completed bool
}, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "burns", arg0)

	outstruct := new(struct {
		User      common.Address
		Amount    *big.Int
		Completed bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.User = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Amount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Completed = *abi.ConvertType(out[2], new(bool)).(*bool)

	return *outstruct, err

}

// Burns is a free data retrieval call binding the contract method 0xa86eb292.
//
// Solidity: function burns(uint256 ) view returns(address user, uint256 amount, bool completed)
func (_Burner *BurnerSession) Burns(arg0 *big.Int) (struct {
	User      common.Address
	Amount    *big.Int
	Completed bool
}, error) {
	return _Burner.Contract.Burns(&_Burner.CallOpts, arg0)
}

// Burns is a free data retrieval call binding the contract method 0xa86eb292.
//
// Solidity: function burns(uint256 ) view returns(address user, uint256 amount, bool completed)
func (_Burner *BurnerCallerSession) Burns(arg0 *big.Int) (struct {
	User      common.Address
	Amount    *big.Int
	Completed bool
}, error) {
	return _Burner.Contract.Burns(&_Burner.CallOpts, arg0)
}

// Flip is a free data retrieval call binding the contract method 0xcde4efa9.
//
// Solidity: function flip() view returns(address)
func (_Burner *BurnerCaller) Flip(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "flip")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Flip is a free data retrieval call binding the contract method 0xcde4efa9.
//
// Solidity: function flip() view returns(address)
func (_Burner *BurnerSession) Flip() (common.Address, error) {
	return _Burner.Contract.Flip(&_Burner.CallOpts)
}

// Flip is a free data retrieval call binding the contract method 0xcde4efa9.
//
// Solidity: function flip() view returns(address)
func (_Burner *BurnerCallerSession) Flip() (common.Address, error) {
	return _Burner.Contract.Flip(&_Burner.CallOpts)
}

// GetAllBurns is a free data retrieval call binding the contract method 0x03b41f74.
//
// Solidity: function getAllBurns() view returns((address,uint256,bool)[])
func (_Burner *BurnerCaller) GetAllBurns(opts *bind.CallOpts) ([]Burnerburn, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "getAllBurns")

	if err != nil {
		return *new([]Burnerburn), err
	}

	out0 := *abi.ConvertType(out[0], new([]Burnerburn)).(*[]Burnerburn)

	return out0, err

}

// GetAllBurns is a free data retrieval call binding the contract method 0x03b41f74.
//
// Solidity: function getAllBurns() view returns((address,uint256,bool)[])
func (_Burner *BurnerSession) GetAllBurns() ([]Burnerburn, error) {
	return _Burner.Contract.GetAllBurns(&_Burner.CallOpts)
}

// GetAllBurns is a free data retrieval call binding the contract method 0x03b41f74.
//
// Solidity: function getAllBurns() view returns((address,uint256,bool)[])
func (_Burner *BurnerCallerSession) GetAllBurns() ([]Burnerburn, error) {
	return _Burner.Contract.GetAllBurns(&_Burner.CallOpts)
}

// GetBurns is a free data retrieval call binding the contract method 0x039fa5de.
//
// Solidity: function getBurns(address account) view returns((address,uint256,bool)[], uint256[], bool[])
func (_Burner *BurnerCaller) GetBurns(opts *bind.CallOpts, account common.Address) ([]Burnerburn, []*big.Int, []bool, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "getBurns", account)

	if err != nil {
		return *new([]Burnerburn), *new([]*big.Int), *new([]bool), err
	}

	out0 := *abi.ConvertType(out[0], new([]Burnerburn)).(*[]Burnerburn)
	out1 := *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)
	out2 := *abi.ConvertType(out[2], new([]bool)).(*[]bool)

	return out0, out1, out2, err

}

// GetBurns is a free data retrieval call binding the contract method 0x039fa5de.
//
// Solidity: function getBurns(address account) view returns((address,uint256,bool)[], uint256[], bool[])
func (_Burner *BurnerSession) GetBurns(account common.Address) ([]Burnerburn, []*big.Int, []bool, error) {
	return _Burner.Contract.GetBurns(&_Burner.CallOpts, account)
}

// GetBurns is a free data retrieval call binding the contract method 0x039fa5de.
//
// Solidity: function getBurns(address account) view returns((address,uint256,bool)[], uint256[], bool[])
func (_Burner *BurnerCallerSession) GetBurns(account common.Address) ([]Burnerburn, []*big.Int, []bool, error) {
	return _Burner.Contract.GetBurns(&_Burner.CallOpts, account)
}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_Burner *BurnerCaller) Gov(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "gov")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_Burner *BurnerSession) Gov() (common.Address, error) {
	return _Burner.Contract.Gov(&_Burner.CallOpts)
}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_Burner *BurnerCallerSession) Gov() (common.Address, error) {
	return _Burner.Contract.Gov(&_Burner.CallOpts)
}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_Burner *BurnerCaller) PendingGov(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "pendingGov")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_Burner *BurnerSession) PendingGov() (common.Address, error) {
	return _Burner.Contract.PendingGov(&_Burner.CallOpts)
}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_Burner *BurnerCallerSession) PendingGov() (common.Address, error) {
	return _Burner.Contract.PendingGov(&_Burner.CallOpts)
}

// Redeemable is a free data retrieval call binding the contract method 0x825a926f.
//
// Solidity: function redeemable(uint256 burn_id) view returns(bool)
func (_Burner *BurnerCaller) Redeemable(opts *bind.CallOpts, burn_id *big.Int) (bool, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "redeemable", burn_id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Redeemable is a free data retrieval call binding the contract method 0x825a926f.
//
// Solidity: function redeemable(uint256 burn_id) view returns(bool)
func (_Burner *BurnerSession) Redeemable(burn_id *big.Int) (bool, error) {
	return _Burner.Contract.Redeemable(&_Burner.CallOpts, burn_id)
}

// Redeemable is a free data retrieval call binding the contract method 0x825a926f.
//
// Solidity: function redeemable(uint256 burn_id) view returns(bool)
func (_Burner *BurnerCallerSession) Redeemable(burn_id *big.Int) (bool, error) {
	return _Burner.Contract.Redeemable(&_Burner.CallOpts, burn_id)
}

// Reedemed is a free data retrieval call binding the contract method 0xda88c1ee.
//
// Solidity: function reedemed() view returns(uint256)
func (_Burner *BurnerCaller) Reedemed(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "reedemed")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reedemed is a free data retrieval call binding the contract method 0xda88c1ee.
//
// Solidity: function reedemed() view returns(uint256)
func (_Burner *BurnerSession) Reedemed() (*big.Int, error) {
	return _Burner.Contract.Reedemed(&_Burner.CallOpts)
}

// Reedemed is a free data retrieval call binding the contract method 0xda88c1ee.
//
// Solidity: function reedemed() view returns(uint256)
func (_Burner *BurnerCallerSession) Reedemed() (*big.Int, error) {
	return _Burner.Contract.Reedemed(&_Burner.CallOpts)
}

// Stflip is a free data retrieval call binding the contract method 0xf025b209.
//
// Solidity: function stflip() view returns(address)
func (_Burner *BurnerCaller) Stflip(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "stflip")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Stflip is a free data retrieval call binding the contract method 0xf025b209.
//
// Solidity: function stflip() view returns(address)
func (_Burner *BurnerSession) Stflip() (common.Address, error) {
	return _Burner.Contract.Stflip(&_Burner.CallOpts)
}

// Stflip is a free data retrieval call binding the contract method 0xf025b209.
//
// Solidity: function stflip() view returns(address)
func (_Burner *BurnerCallerSession) Stflip() (common.Address, error) {
	return _Burner.Contract.Stflip(&_Burner.CallOpts)
}

// Subtract is a free data retrieval call binding the contract method 0x3ef5e445.
//
// Solidity: function subtract(uint256 a, uint256 b) pure returns(uint256)
func (_Burner *BurnerCaller) Subtract(opts *bind.CallOpts, a *big.Int, b *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "subtract", a, b)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Subtract is a free data retrieval call binding the contract method 0x3ef5e445.
//
// Solidity: function subtract(uint256 a, uint256 b) pure returns(uint256)
func (_Burner *BurnerSession) Subtract(a *big.Int, b *big.Int) (*big.Int, error) {
	return _Burner.Contract.Subtract(&_Burner.CallOpts, a, b)
}

// Subtract is a free data retrieval call binding the contract method 0x3ef5e445.
//
// Solidity: function subtract(uint256 a, uint256 b) pure returns(uint256)
func (_Burner *BurnerCallerSession) Subtract(a *big.Int, b *big.Int) (*big.Int, error) {
	return _Burner.Contract.Subtract(&_Burner.CallOpts, a, b)
}

// Sums is a free data retrieval call binding the contract method 0x1f564a45.
//
// Solidity: function sums(uint256 ) view returns(uint256)
func (_Burner *BurnerCaller) Sums(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "sums", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Sums is a free data retrieval call binding the contract method 0x1f564a45.
//
// Solidity: function sums(uint256 ) view returns(uint256)
func (_Burner *BurnerSession) Sums(arg0 *big.Int) (*big.Int, error) {
	return _Burner.Contract.Sums(&_Burner.CallOpts, arg0)
}

// Sums is a free data retrieval call binding the contract method 0x1f564a45.
//
// Solidity: function sums(uint256 ) view returns(uint256)
func (_Burner *BurnerCallerSession) Sums(arg0 *big.Int) (*big.Int, error) {
	return _Burner.Contract.Sums(&_Burner.CallOpts, arg0)
}

// TotalPendingBurns is a free data retrieval call binding the contract method 0x5fc63102.
//
// Solidity: function totalPendingBurns() view returns(uint256)
func (_Burner *BurnerCaller) TotalPendingBurns(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Burner.contract.Call(opts, &out, "totalPendingBurns")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalPendingBurns is a free data retrieval call binding the contract method 0x5fc63102.
//
// Solidity: function totalPendingBurns() view returns(uint256)
func (_Burner *BurnerSession) TotalPendingBurns() (*big.Int, error) {
	return _Burner.Contract.TotalPendingBurns(&_Burner.CallOpts)
}

// TotalPendingBurns is a free data retrieval call binding the contract method 0x5fc63102.
//
// Solidity: function totalPendingBurns() view returns(uint256)
func (_Burner *BurnerCallerSession) TotalPendingBurns() (*big.Int, error) {
	return _Burner.Contract.TotalPendingBurns(&_Burner.CallOpts)
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_Burner *BurnerTransactor) AcceptGov(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Burner.contract.Transact(opts, "_acceptGov")
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_Burner *BurnerSession) AcceptGov() (*types.Transaction, error) {
	return _Burner.Contract.AcceptGov(&_Burner.TransactOpts)
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_Burner *BurnerTransactorSession) AcceptGov() (*types.Transaction, error) {
	return _Burner.Contract.AcceptGov(&_Burner.TransactOpts)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_Burner *BurnerTransactor) SetPendingGov(opts *bind.TransactOpts, pendingGov_ common.Address) (*types.Transaction, error) {
	return _Burner.contract.Transact(opts, "_setPendingGov", pendingGov_)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_Burner *BurnerSession) SetPendingGov(pendingGov_ common.Address) (*types.Transaction, error) {
	return _Burner.Contract.SetPendingGov(&_Burner.TransactOpts, pendingGov_)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_Burner *BurnerTransactorSession) SetPendingGov(pendingGov_ common.Address) (*types.Transaction, error) {
	return _Burner.Contract.SetPendingGov(&_Burner.TransactOpts, pendingGov_)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns(uint256)
func (_Burner *BurnerTransactor) Burn(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Burner.contract.Transact(opts, "burn", amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns(uint256)
func (_Burner *BurnerSession) Burn(amount *big.Int) (*types.Transaction, error) {
	return _Burner.Contract.Burn(&_Burner.TransactOpts, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns(uint256)
func (_Burner *BurnerTransactorSession) Burn(amount *big.Int) (*types.Transaction, error) {
	return _Burner.Contract.Burn(&_Burner.TransactOpts, amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_Burner *BurnerTransactor) Deposit(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Burner.contract.Transact(opts, "deposit", amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_Burner *BurnerSession) Deposit(amount *big.Int) (*types.Transaction, error) {
	return _Burner.Contract.Deposit(&_Burner.TransactOpts, amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_Burner *BurnerTransactorSession) Deposit(amount *big.Int) (*types.Transaction, error) {
	return _Burner.Contract.Deposit(&_Burner.TransactOpts, amount)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x2f940c70.
//
// Solidity: function emergencyWithdraw(uint256 amount, address token) returns()
func (_Burner *BurnerTransactor) EmergencyWithdraw(opts *bind.TransactOpts, amount *big.Int, token common.Address) (*types.Transaction, error) {
	return _Burner.contract.Transact(opts, "emergencyWithdraw", amount, token)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x2f940c70.
//
// Solidity: function emergencyWithdraw(uint256 amount, address token) returns()
func (_Burner *BurnerSession) EmergencyWithdraw(amount *big.Int, token common.Address) (*types.Transaction, error) {
	return _Burner.Contract.EmergencyWithdraw(&_Burner.TransactOpts, amount, token)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x2f940c70.
//
// Solidity: function emergencyWithdraw(uint256 amount, address token) returns()
func (_Burner *BurnerTransactorSession) EmergencyWithdraw(amount *big.Int, token common.Address) (*types.Transaction, error) {
	return _Burner.Contract.EmergencyWithdraw(&_Burner.TransactOpts, amount, token)
}

// GovWithdraw is a paid mutator transaction binding the contract method 0x07ceeee4.
//
// Solidity: function govWithdraw(uint256 amount) returns()
func (_Burner *BurnerTransactor) GovWithdraw(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Burner.contract.Transact(opts, "govWithdraw", amount)
}

// GovWithdraw is a paid mutator transaction binding the contract method 0x07ceeee4.
//
// Solidity: function govWithdraw(uint256 amount) returns()
func (_Burner *BurnerSession) GovWithdraw(amount *big.Int) (*types.Transaction, error) {
	return _Burner.Contract.GovWithdraw(&_Burner.TransactOpts, amount)
}

// GovWithdraw is a paid mutator transaction binding the contract method 0x07ceeee4.
//
// Solidity: function govWithdraw(uint256 amount) returns()
func (_Burner *BurnerTransactorSession) GovWithdraw(amount *big.Int) (*types.Transaction, error) {
	return _Burner.Contract.GovWithdraw(&_Burner.TransactOpts, amount)
}

// Redeem is a paid mutator transaction binding the contract method 0xdb006a75.
//
// Solidity: function redeem(uint256 burn_id) returns()
func (_Burner *BurnerTransactor) Redeem(opts *bind.TransactOpts, burn_id *big.Int) (*types.Transaction, error) {
	return _Burner.contract.Transact(opts, "redeem", burn_id)
}

// Redeem is a paid mutator transaction binding the contract method 0xdb006a75.
//
// Solidity: function redeem(uint256 burn_id) returns()
func (_Burner *BurnerSession) Redeem(burn_id *big.Int) (*types.Transaction, error) {
	return _Burner.Contract.Redeem(&_Burner.TransactOpts, burn_id)
}

// Redeem is a paid mutator transaction binding the contract method 0xdb006a75.
//
// Solidity: function redeem(uint256 burn_id) returns()
func (_Burner *BurnerTransactorSession) Redeem(burn_id *big.Int) (*types.Transaction, error) {
	return _Burner.Contract.Redeem(&_Burner.TransactOpts, burn_id)
}

// BurnerBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the Burner contract.
type BurnerBurnIterator struct {
	Event *BurnerBurn // Event containing the contract specifics and raw log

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
func (it *BurnerBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BurnerBurn)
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
		it.Event = new(BurnerBurn)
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
func (it *BurnerBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BurnerBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BurnerBurn represents a Burn event raised by the Burner contract.
type BurnerBurn struct {
	Amount *big.Int
	BurnId *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0x410c5c259085cde81fedf70c1aa308ec839373c26e9b7ada6560a2aca0254eb6.
//
// Solidity: event Burn(uint256 amount, uint256 burn_id)
func (_Burner *BurnerFilterer) FilterBurn(opts *bind.FilterOpts) (*BurnerBurnIterator, error) {

	logs, sub, err := _Burner.contract.FilterLogs(opts, "Burn")
	if err != nil {
		return nil, err
	}
	return &BurnerBurnIterator{contract: _Burner.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0x410c5c259085cde81fedf70c1aa308ec839373c26e9b7ada6560a2aca0254eb6.
//
// Solidity: event Burn(uint256 amount, uint256 burn_id)
func (_Burner *BurnerFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *BurnerBurn) (event.Subscription, error) {

	logs, sub, err := _Burner.contract.WatchLogs(opts, "Burn")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BurnerBurn)
				if err := _Burner.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0x410c5c259085cde81fedf70c1aa308ec839373c26e9b7ada6560a2aca0254eb6.
//
// Solidity: event Burn(uint256 amount, uint256 burn_id)
func (_Burner *BurnerFilterer) ParseBurn(log types.Log) (*BurnerBurn, error) {
	event := new(BurnerBurn)
	if err := _Burner.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BurnerNewGovIterator is returned from FilterNewGov and is used to iterate over the raw logs and unpacked data for NewGov events raised by the Burner contract.
type BurnerNewGovIterator struct {
	Event *BurnerNewGov // Event containing the contract specifics and raw log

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
func (it *BurnerNewGovIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BurnerNewGov)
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
		it.Event = new(BurnerNewGov)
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
func (it *BurnerNewGovIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BurnerNewGovIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BurnerNewGov represents a NewGov event raised by the Burner contract.
type BurnerNewGov struct {
	OldGov common.Address
	NewGov common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterNewGov is a free log retrieval operation binding the contract event 0x1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d5523.
//
// Solidity: event NewGov(address oldGov, address newGov)
func (_Burner *BurnerFilterer) FilterNewGov(opts *bind.FilterOpts) (*BurnerNewGovIterator, error) {

	logs, sub, err := _Burner.contract.FilterLogs(opts, "NewGov")
	if err != nil {
		return nil, err
	}
	return &BurnerNewGovIterator{contract: _Burner.contract, event: "NewGov", logs: logs, sub: sub}, nil
}

// WatchNewGov is a free log subscription operation binding the contract event 0x1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d5523.
//
// Solidity: event NewGov(address oldGov, address newGov)
func (_Burner *BurnerFilterer) WatchNewGov(opts *bind.WatchOpts, sink chan<- *BurnerNewGov) (event.Subscription, error) {

	logs, sub, err := _Burner.contract.WatchLogs(opts, "NewGov")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BurnerNewGov)
				if err := _Burner.contract.UnpackLog(event, "NewGov", log); err != nil {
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
func (_Burner *BurnerFilterer) ParseNewGov(log types.Log) (*BurnerNewGov, error) {
	event := new(BurnerNewGov)
	if err := _Burner.contract.UnpackLog(event, "NewGov", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BurnerNewPendingGovIterator is returned from FilterNewPendingGov and is used to iterate over the raw logs and unpacked data for NewPendingGov events raised by the Burner contract.
type BurnerNewPendingGovIterator struct {
	Event *BurnerNewPendingGov // Event containing the contract specifics and raw log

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
func (it *BurnerNewPendingGovIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BurnerNewPendingGov)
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
		it.Event = new(BurnerNewPendingGov)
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
func (it *BurnerNewPendingGovIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BurnerNewPendingGovIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BurnerNewPendingGov represents a NewPendingGov event raised by the Burner contract.
type BurnerNewPendingGov struct {
	OldPendingGov common.Address
	NewPendingGov common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterNewPendingGov is a free log retrieval operation binding the contract event 0x6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e.
//
// Solidity: event NewPendingGov(address oldPendingGov, address newPendingGov)
func (_Burner *BurnerFilterer) FilterNewPendingGov(opts *bind.FilterOpts) (*BurnerNewPendingGovIterator, error) {

	logs, sub, err := _Burner.contract.FilterLogs(opts, "NewPendingGov")
	if err != nil {
		return nil, err
	}
	return &BurnerNewPendingGovIterator{contract: _Burner.contract, event: "NewPendingGov", logs: logs, sub: sub}, nil
}

// WatchNewPendingGov is a free log subscription operation binding the contract event 0x6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e.
//
// Solidity: event NewPendingGov(address oldPendingGov, address newPendingGov)
func (_Burner *BurnerFilterer) WatchNewPendingGov(opts *bind.WatchOpts, sink chan<- *BurnerNewPendingGov) (event.Subscription, error) {

	logs, sub, err := _Burner.contract.WatchLogs(opts, "NewPendingGov")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BurnerNewPendingGov)
				if err := _Burner.contract.UnpackLog(event, "NewPendingGov", log); err != nil {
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
func (_Burner *BurnerFilterer) ParseNewPendingGov(log types.Log) (*BurnerNewPendingGov, error) {
	event := new(BurnerNewPendingGov)
	if err := _Burner.contract.UnpackLog(event, "NewPendingGov", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

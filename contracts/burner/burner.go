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
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"stflip_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"gov_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"flip_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"burn_id\",\"type\":\"uint256\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldGov\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newGov\",\"type\":\"address\"}],\"name\":\"NewGov\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldPendingGov\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newPendingGov\",\"type\":\"address\"}],\"name\":\"NewPendingGov\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"_acceptGov\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pendingGov_\",\"type\":\"address\"}],\"name\":\"_setPendingGov\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"balance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"burns\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"completed\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"emergencyWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"flip\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"getBurns\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"completed\",\"type\":\"bool\"}],\"internalType\":\"structBurner.burn_[]\",\"name\":\"\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"bool[]\",\"name\":\"\",\"type\":\"bool[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gov\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"govWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingGov\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"burn_id\",\"type\":\"uint256\"}],\"name\":\"redeem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"burn_id\",\"type\":\"uint256\"}],\"name\":\"redeemable\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reedemed\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stflip\",\"outputs\":[{\"internalType\":\"contractstFlip\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"a\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"b\",\"type\":\"uint256\"}],\"name\":\"subtract\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"sums\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalPendingBurns\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x6080604052600060025560006003553480156200001b57600080fd5b506040516200240738038062002407833981810160405281019062000041919062000221565b82600660006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550816000806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555080600760006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555060046040518060600160405280600073ffffffffffffffffffffffffffffffffffffffff1681526020016000815260200160011515815250908060018154018082558091505060019003906000526020600020906003020160009091909190915060008201518160000160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055506020820151816001015560408201518160020160006101000a81548160ff0219169083151502179055505050600560009080600181540180825580915050600190039060005260206000200160009091909190915055505050620002d0565b6000815190506200021b81620002b6565b92915050565b6000806000606084860312156200023d576200023c620002b1565b5b60006200024d868287016200020a565b935050602062000260868287016200020a565b925050604062000273868287016200020a565b9150509250925092565b60006200028a8262000291565b9050919050565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b600080fd5b620002c1816200027d565b8114620002cd57600080fd5b50565b61212780620002e06000396000f3fe608060405234801561001057600080fd5b50600436106101215760003560e01c80635fc63102116100ad578063b6b55f2511610071578063b6b55f2514610320578063cde4efa91461033c578063da88c1ee1461035a578063db006a7514610378578063f025b2091461039457610121565b80635fc631021461026657806373f03dff14610284578063825a926f146102a0578063a86eb292146102d0578063b69ef8a81461030257610121565b806325240810116100f457806325240810146101c25780632f940c70146101e05780633ef5e445146101fc57806342966c681461022c5780634bda2e201461025c57610121565b8063039fa5de1461012657806307ceeee41461015857806312d43a51146101745780631f564a4514610192575b600080fd5b610140600480360381019061013b9190611743565b6103b2565b60405161014f93929190611bcd565b60405180910390f35b610172600480360381019061016d919061179d565b61067c565b005b61017c6107a2565b6040516101899190611af2565b60405180910390f35b6101ac60048036038101906101a7919061179d565b6107c6565b6040516101b99190611cea565b60405180910390f35b6101ca6107ea565b6040516101d79190611af2565b60405180910390f35b6101fa60048036038101906101f591906117ca565b610810565b005b6102166004803603810190610211919061180a565b6108fa565b6040516102239190611cea565b60405180910390f35b6102466004803603810190610241919061179d565b610919565b6040516102539190611cea565b60405180910390f35b610264610c1c565b005b61026e610dd2565b60405161027b9190611cea565b60405180910390f35b61029e60048036038101906102999190611743565b610e6f565b005b6102ba60048036038101906102b5919061179d565b610f6c565b6040516102c79190611c19565b60405180910390f35b6102ea60048036038101906102e5919061179d565b610ff6565b6040516102f993929190611b96565b60405180910390f35b61030a61105d565b6040516103179190611cea565b60405180910390f35b61033a6004803603810190610335919061179d565b611063565b005b61034461118b565b6040516103519190611c34565b60405180910390f35b6103626111b1565b60405161036f9190611cea565b60405180910390f35b610392600480360381019061038d919061179d565b6111b7565b005b61039c6114a7565b6040516103a99190611c4f565b60405180910390f35b606080606060006103c2856114cd565b90506000815167ffffffffffffffff8111156103e1576103e0611fd4565b5b60405190808252806020026020018201604052801561041a57816020015b6104076116cb565b8152602001906001900390816103ff5790505b5090506000825167ffffffffffffffff81111561043a57610439611fd4565b5b6040519080825280602002602001820160405280156104685781602001602082028036833780820191505090505b50905060005b835181101561066857600484828151811061048c5761048b611fa5565b5b6020026020010151815481106104a5576104a4611fa5565b5b90600052602060002090600302016040518060600160405290816000820160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001600182015481526020016002820160009054906101000a900460ff16151515158152505083828151811061054c5761054b611fa5565b5b60200260200101819052506000151560048583815181106105705761056f611fa5565b5b60200260200101518154811061058957610588611fa5565b5b906000526020600020906003020160020160009054906101000a900460ff1615151480156105fc57506002546105f960058684815181106105cd576105cc611fa5565b5b6020026020010151815481106105e6576105e5611fa5565b5b90600052602060002001546003546108fa565b11155b1561062d57600182828151811061061657610615611fa5565b5b602002602001019015159081151581525050610655565b600082828151811061064257610641611fa5565b5b6020026020010190151590811515815250505b808061066090611f2d565b91505061046e565b508183829550955095505050509193909250565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146106d457600080fd5b600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663a9059cbb33836040518363ffffffff1660e01b8152600401610731929190611b6d565b602060405180830381600087803b15801561074b57600080fd5b505af115801561075f573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906107839190611770565b506107998160025461169f90919063ffffffff16565b60028190555050565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600581815481106107d657600080fd5b906000526020600020016000915090505481565b600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461086857600080fd5b8073ffffffffffffffffffffffffffffffffffffffff1663a9059cbb33846040518363ffffffff1660e01b81526004016108a3929190611b6d565b602060405180830381600087803b1580156108bd57600080fd5b505af11580156108d1573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906108f59190611770565b505050565b60008183101561090d5760009050610913565b81830390505b92915050565b6000600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff166323b872dd3330856040518463ffffffff1660e01b815260040161097a93929190611b36565b602060405180830381600087803b15801561099457600080fd5b505af11580156109a8573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906109cc9190611770565b50600460405180606001604052803373ffffffffffffffffffffffffffffffffffffffff16815260200184815260200160001515815250908060018154018082558091505060019003906000526020600020906003020160009091909190915060008201518160000160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055506020820151816001015560408201518160020160006101000a81548160ff02191690831515021790555050506005610ae360056001600580549050610ab89190611e69565b81548110610ac957610ac8611fa5565b5b9060005260206000200154846116b590919063ffffffff16565b9080600181540180825580915050600190039060005260206000200160009091909190915055600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663fcd3533c83306040518363ffffffff1660e01b8152600401610b66929190611d05565b602060405180830381600087803b158015610b8057600080fd5b505af1158015610b94573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610bb89190611770565b507f410c5c259085cde81fedf70c1aa308ec839373c26e9b7ada6560a2aca0254eb6826001600480549050610bed9190611e69565b604051610bfb929190611d2e565b60405180910390a16001600480549050610c159190611e69565b9050919050565b600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610cac576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610ca390611caa565b60405180910390fd5b60008060009054906101000a900473ffffffffffffffffffffffffffffffffffffffff169050600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff166000806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055506000600160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d55238160008054906101000a900473ffffffffffffffffffffffffffffffffffffffff16604051610dc7929190611b0d565b60405180910390a150565b6000806000905060005b600480549050811015610e675760048181548110610dfd57610dfc611fa5565b5b906000526020600020906003020160020160009054906101000a900460ff16610e545760048181548110610e3457610e33611fa5565b5b90600052602060002090600302016001015482610e519190611e13565b91505b8080610e5f90611f2d565b915050610ddc565b508091505090565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610ec757600080fd5b6000600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905081600160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e8183604051610f60929190611b0d565b60405180910390a15050565b600080151560048381548110610f8557610f84611fa5565b5b906000526020600020906003020160020160009054906101000a900460ff161515148015610fde5750600254610fdb60058481548110610fc857610fc7611fa5565b5b90600052602060002001546003546108fa565b11155b15610fec5760019050610ff1565b600090505b919050565b6004818154811061100657600080fd5b90600052602060002090600302016000915090508060000160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff16908060010154908060020160009054906101000a900460ff16905083565b60025481565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146110bb57600080fd5b600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff166323b872dd3330846040518463ffffffff1660e01b815260040161111a93929190611b36565b602060405180830381600087803b15801561113457600080fd5b505af1158015611148573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061116c9190611770565b50611182816002546116b590919063ffffffff16565b60028190555050565b600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b60035481565b3373ffffffffffffffffffffffffffffffffffffffff16600482815481106111e2576111e1611fa5565b5b906000526020600020906003020160000160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff161461126a576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161126190611c6a565b60405180910390fd5b600015156004828154811061128257611281611fa5565b5b906000526020600020906003020160020160009054906101000a900460ff161515146112e3576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016112da90611c8a565b60405180910390fd5b600254611310600583815481106112fd576112fc611fa5565b5b90600052602060002001546003546108fa565b1115611351576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161134890611cca565b60405180910390fd5b600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663a9059cbb33600484815481106113a4576113a3611fa5565b5b9060005260206000209060030201600101546040518363ffffffff1660e01b81526004016113d3929190611b6d565b602060405180830381600087803b1580156113ed57600080fd5b505af1158015611401573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906114259190611770565b5060016004828154811061143c5761143b611fa5565b5b906000526020600020906003020160020160006101000a81548160ff02191690831515021790555061149e6004828154811061147b5761147a611fa5565b5b9060005260206000209060030201600101546003546116b590919063ffffffff16565b60038190555050565b600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6060600060048054905067ffffffffffffffff8111156114f0576114ef611fd4565b5b60405190808252806020026020018201604052801561151e5781602001602082028036833780820191505090505b5090506000805b6004805490508110156115ed578473ffffffffffffffffffffffffffffffffffffffff166004828154811061155d5761155c611fa5565b5b906000526020600020906003020160000160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1614156115da57808383815181106115bf576115be611fa5565b5b60200260200101818152505081806115d690611f2d565b9250505b80806115e590611f2d565b915050611525565b5060008167ffffffffffffffff81111561160a57611609611fd4565b5b6040519080825280602002602001820160405280156116385781602001602082028036833780820191505090505b50905060005b828110156116935783818151811061165957611658611fa5565b5b602002602001015182828151811061167457611673611fa5565b5b602002602001018181525050808061168b90611f2d565b91505061163e565b50809350505050919050565b600081836116ad9190611e69565b905092915050565b600081836116c39190611e13565b905092915050565b6040518060600160405280600073ffffffffffffffffffffffffffffffffffffffff168152602001600081526020016000151581525090565b600081359050611713816120ac565b92915050565b600081519050611728816120c3565b92915050565b60008135905061173d816120da565b92915050565b60006020828403121561175957611758612003565b5b600061176784828501611704565b91505092915050565b60006020828403121561178657611785612003565b5b600061179484828501611719565b91505092915050565b6000602082840312156117b3576117b2612003565b5b60006117c18482850161172e565b91505092915050565b600080604083850312156117e1576117e0612003565b5b60006117ef8582860161172e565b925050602061180085828601611704565b9150509250929050565b6000806040838503121561182157611820612003565b5b600061182f8582860161172e565b92505060206118408582860161172e565b9150509250929050565b600061185683836119ca565b60208301905092915050565b600061186e8383611a92565b60608301905092915050565b60006118868383611ad4565b60208301905092915050565b61189b81611e9d565b82525050565b6118aa81611e9d565b82525050565b60006118bb82611d87565b6118c58185611dcf565b93506118d083611d57565b8060005b838110156119015781516118e8888261184a565b97506118f383611da8565b9250506001810190506118d4565b5085935050505092915050565b600061191982611d92565b6119238185611de0565b935061192e83611d67565b8060005b8381101561195f5781516119468882611862565b975061195183611db5565b925050600181019050611932565b5085935050505092915050565b600061197782611d9d565b6119818185611df1565b935061198c83611d77565b8060005b838110156119bd5781516119a4888261187a565b97506119af83611dc2565b925050600181019050611990565b5085935050505092915050565b6119d381611eaf565b82525050565b6119e281611eaf565b82525050565b6119f181611ee5565b82525050565b611a0081611ef7565b82525050565b6000611a13600583611e02565b9150611a1e82612008565b602082019050919050565b6000611a36600983611e02565b9150611a4182612031565b602082019050919050565b6000611a59600883611e02565b9150611a648261205a565b602082019050919050565b6000611a7c601483611e02565b9150611a8782612083565b602082019050919050565b606082016000820151611aa86000850182611892565b506020820151611abb6020850182611ad4565b506040820151611ace60408501826119ca565b50505050565b611add81611edb565b82525050565b611aec81611edb565b82525050565b6000602082019050611b0760008301846118a1565b92915050565b6000604082019050611b2260008301856118a1565b611b2f60208301846118a1565b9392505050565b6000606082019050611b4b60008301866118a1565b611b5860208301856118a1565b611b656040830184611ae3565b949350505050565b6000604082019050611b8260008301856118a1565b611b8f6020830184611ae3565b9392505050565b6000606082019050611bab60008301866118a1565b611bb86020830185611ae3565b611bc560408301846119d9565b949350505050565b60006060820190508181036000830152611be7818661190e565b90508181036020830152611bfb818561196c565b90508181036040830152611c0f81846118b0565b9050949350505050565b6000602082019050611c2e60008301846119d9565b92915050565b6000602082019050611c4960008301846119e8565b92915050565b6000602082019050611c6460008301846119f7565b92915050565b60006020820190508181036000830152611c8381611a06565b9050919050565b60006020820190508181036000830152611ca381611a29565b9050919050565b60006020820190508181036000830152611cc381611a4c565b9050919050565b60006020820190508181036000830152611ce381611a6f565b9050919050565b6000602082019050611cff6000830184611ae3565b92915050565b6000604082019050611d1a6000830185611ae3565b611d2760208301846118a1565b9392505050565b6000604082019050611d436000830185611ae3565b611d506020830184611ae3565b9392505050565b6000819050602082019050919050565b6000819050602082019050919050565b6000819050602082019050919050565b600081519050919050565b600081519050919050565b600081519050919050565b6000602082019050919050565b6000602082019050919050565b6000602082019050919050565b600082825260208201905092915050565b600082825260208201905092915050565b600082825260208201905092915050565b600082825260208201905092915050565b6000611e1e82611edb565b9150611e2983611edb565b9250827fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff03821115611e5e57611e5d611f76565b5b828201905092915050565b6000611e7482611edb565b9150611e7f83611edb565b925082821015611e9257611e91611f76565b5b828203905092915050565b6000611ea882611ebb565b9050919050565b60008115159050919050565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b6000819050919050565b6000611ef082611f09565b9050919050565b6000611f0282611f09565b9050919050565b6000611f1482611f1b565b9050919050565b6000611f2682611ebb565b9050919050565b6000611f3882611edb565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff821415611f6b57611f6a611f76565b5b600182019050919050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b600080fd5b7f2175736572000000000000000000000000000000000000000000000000000000600082015250565b7f636f6d706c657465640000000000000000000000000000000000000000000000600082015250565b7f2170656e64696e67000000000000000000000000000000000000000000000000600082015250565b7f696e73756666696369656e742062616c616e6365000000000000000000000000600082015250565b6120b581611e9d565b81146120c057600080fd5b50565b6120cc81611eaf565b81146120d757600080fd5b50565b6120e381611edb565b81146120ee57600080fd5b5056fea26469706673582212203145e4feec0eec8a8e5d18de706d26f24b1e7f3a16fd6a94df74f3da60ebd79664736f6c63430008070033",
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

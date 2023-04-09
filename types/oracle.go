package types

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"math/big"

	mTypes "github.com/thunderhead-labs/mls/types"
	"github.com/thunderhead-labs/mls/utils"

	"github.com/centrifuge/go-substrate-rpc-client/v4"
	"github.com/centrifuge/go-substrate-rpc-client/v4/scale"
	substrateTypes "github.com/centrifuge/go-substrate-rpc-client/v4/types"

	"github.com/thunderhead-labs/mls-flip/contracts/erc20"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"gorm.io/gorm"
)

type OracleConfig struct {
	ApiURL        string `json:"api_url"`
	NodeURL       string `json:"node_url"`
	FlipAddress   string `json:"flip_address"`
	OutputAddress string `json:"output_address"`
}

type Oracle struct {
	MLS              *mTypes.MLS
	Node             *gsrpc.SubstrateAPI
	Config           *OracleConfig
	FlipContract     *erc20.Erc20
	ChainflipIndexer *ChainflipIndexer
}

type Holder struct {
	gorm.Model
	Address    string `gorm:"not null"`
	Settlement bool
}

type Node struct {
	gorm.Model
	Address string `gorm:"not null"`
}

func NewOracle(config *OracleConfig) *Oracle {
	return &Oracle{
		Config: config,
	}
}

func (o *Oracle) Initialize(mls *mTypes.MLS) error {
	node, err := gsrpc.NewSubstrateAPI(o.Config.NodeURL)
	if err != nil {
		return err
	}

	flip, err := erc20.NewErc20(common.HexToAddress(o.Config.FlipAddress), mls.NodeAggregator)
	if err != nil {
		return err
	}

	o.MLS = mls
	o.Node = node
	o.FlipContract = flip
	o.ChainflipIndexer = NewChainflipIndexer(o.Config.ApiURL)

	if err := o.MLS.CurrentTx.AutoMigrate(&Holder{}); err != nil {
		return err
	}

	if err := o.MLS.CurrentTx.AutoMigrate(&Node{}); err != nil {
		return err
	}

	return nil
}

func getTimestamp(block substrateTypes.Block) (uint64, error) {
	// iterate through the extrinsics and find the timestamp
	for _, extrinsic := range block.Extrinsics {
		// fmt.Println(extrinsic)
		var u substrateTypes.UCompact

		buf := bytes.NewBuffer(extrinsic.Method.Args)

		dec := scale.NewDecoder(buf)

		err := dec.Decode(&u)
		if err != nil {
			return 0, err
		}

		return uint64(u.Int64() / 1000), nil
	}
	return 0, nil
}

func getAverageBlockTime(rpc *gsrpc.SubstrateAPI) (float64, error) {
	// get the latest block
	latestBlockHash, err := rpc.RPC.Chain.GetBlockHashLatest()
	latestBlock, err := rpc.RPC.Chain.GetBlock(latestBlockHash)
	if err != nil {
		return 0, err
	}

	// get the block 10000 blocks before the latest block
	latestBlockNumber := uint64(latestBlock.Block.Header.Number)
	previousBlockNumber := latestBlockNumber - 10000
	previousBlockHash, err := rpc.RPC.Chain.GetBlockHash(previousBlockNumber)
	previousBlock, err := rpc.RPC.Chain.GetBlock(previousBlockHash)
	if err != nil {
		return 0, err
	}

	// get the timestamp of the latest block
	latestTimestamp, err := getTimestamp(latestBlock.Block)
	if err != nil {
		return 0, err
	}

	// get the timestamp of the previous block
	previousTimestamp, err := getTimestamp(previousBlock.Block)
	if err != nil {
		return 0, err
	}

	// calculate the average block time
	averageBlockTime := float64(latestTimestamp-previousTimestamp) / 10000

	return averageBlockTime, nil
}

func getMatchingBlock(ctx context.Context, rpc *gsrpc.SubstrateAPI, eth *utils.Client, height int64) (int64, error) {
	block, err := eth.BlockByNumber(ctx, big.NewInt(height))
	if err != nil {
		return 0, err
	}

	averageBlockTime, err := getAverageBlockTime(rpc)
	if err != nil {
		return 0, err
	}

	// get latest block
	estBlockHash, err := rpc.RPC.Chain.GetBlockHashLatest()
	if err != nil {
		return 0, err
	}

	estBlock, err := rpc.RPC.Chain.GetBlock(estBlockHash)
	if err != nil {
		return 0, err
	}

	estTimestamp, err := getTimestamp(estBlock.Block)
	if err != nil {
		return 0, err
	}

	for {
		if math.Abs(float64(block.Time())-float64(estTimestamp)) < 60 {
			return int64(estBlock.Block.Header.Number), nil
		}

		timeDifference := float64(block.Time()) - float64(estTimestamp)
		blockDifference := int64(timeDifference / averageBlockTime)
		estBlockNumber := int64(estBlock.Block.Header.Number) + blockDifference
		estBlockHash, err := rpc.RPC.Chain.GetBlockHash(uint64(estBlockNumber))
		if err != nil {
			return 0, err
		}

		estBlock, err = rpc.RPC.Chain.GetBlock(estBlockHash)
		if err != nil {
			return 0, err
		}

		estTimestamp, err = getTimestamp(estBlock.Block)
		if err != nil {
			return 0, err
		}
	}
}

func (o *Oracle) GetBalances(h uint64) (*big.Int, error) {
	height := big.NewInt(int64(h))

	callOpts := &bind.CallOpts{
		Pending:     false,
		From:        common.Address{},
		BlockNumber: height,
		Context:     o.MLS.Ctx,
	}
	balance := new(big.Int)

	var holders []Holder
	if err := o.MLS.CurrentTx.Find(&holders).Error; err != nil {
		return nil, err
	}

	for _, holder := range holders {
		holderBalance, err := o.FlipContract.BalanceOf(callOpts, common.HexToAddress(holder.Address))
		if err != nil {
			return nil, err
		}
		o.MLS.Logger.Info(fmt.Sprintf("%s balance: %v", holder.Address, holderBalance))
		if holder.Settlement {
			f := new(big.Float).SetInt(holderBalance)
			f = f.Mul(f, big.NewFloat(o.MLS.Config.RewardShare))

			i, _ := f.Int(nil)

			balance.Add(balance, i)
		} else {
			balance.Add(balance, holderBalance)
		}
	}

	var nodes []Node
	if err := o.MLS.CurrentTx.Find(&nodes).Error; err != nil {
		return nil, err
	}

	chainflipHeight, err := getMatchingBlock(o.MLS.Ctx, o.Node, o.MLS.NodeAggregator, int64(h))
	if err != nil {
		o.MLS.Logger.Info("error getting matching block", err)
		return nil, err
	}

	var settlement string
	for _, holder := range holders {
		if holder.Settlement {
			settlement = holder.Address
		}
	}

	for _, node := range nodes {
		nodeBalance, rewards, err := o.ChainflipIndexer.GetBalance(node.Address, height.Int64(), uint64(chainflipHeight), settlement, o.Config.OutputAddress)
		if err != nil {
			return nil, err
		}

		o.MLS.Logger.Info(fmt.Sprintf("Node %s has balance %s and rewards %s", node.Address, nodeBalance, rewards))

		// check if the balance is below 0
		if rewards.Cmp(big.NewInt(0)) == -1 {
			balance.Add(balance, rewards)
		} else {
			f := new(big.Float).SetInt(rewards)
			f = f.Mul(f, big.NewFloat(o.MLS.Config.RewardShare))
			// convert f back to big.Int
			i, _ := f.Int(nil)

			balance.Add(balance, i)
		}

		balance.Add(balance, nodeBalance)
	}

	o.MLS.Logger.Info("Total balance", "balance", balance)
	return balance, nil
}

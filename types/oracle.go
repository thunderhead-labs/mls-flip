package types

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	mTypes "github.com/thunderhead-labs/mls/types"
	"github.com/thunderhead-labs/mls/utils"

	"github.com/centrifuge/go-substrate-rpc-client/v4"
	"github.com/centrifuge/go-substrate-rpc-client/v4/scale"
	"github.com/centrifuge/go-substrate-rpc-client/v4/types"
	substrateTypes "github.com/centrifuge/go-substrate-rpc-client/v4/types"

	"github.com/thunderhead-labs/mls-flip/chainflip/flip"
	"github.com/thunderhead-labs/mls-flip/contracts/gateway"
	"github.com/thunderhead-labs/mls-flip/contracts/output"
)

type OracleConfig struct {
	NodeURL        string `json:"node_url"`
	OutputAddress  string `json:"output_address"`
	GatewayAddress string `json:"gateway_address"`
}

type Oracle struct {
	MLS     *mTypes.MLS
	Node    *gsrpc.SubstrateAPI
	Config  *OracleConfig
	Output  *output.Output
	Gateway *gateway.Gateway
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

	output, err := output.NewOutput(common.HexToAddress(o.Config.OutputAddress), mls.NodeAggregator)
	if err != nil {
		return err
	}

	gateway, err := gateway.NewGateway(common.HexToAddress(o.Config.GatewayAddress), mls.NodeAggregator)
	if err != nil {
		return err
	}

	o.MLS = mls
	o.Node = node
	o.Output = output
	o.Gateway = gateway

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

func (o *Oracle) GetAllBalances(h uint64) ([]*big.Int, [][32]byte, error) {
	nodes, err := o.Output.GetValidators(&bind.CallOpts{BlockNumber: big.NewInt(int64(h))})
	if err != nil {
		return nil, nil, err
	}

	o.MLS.Logger.Info(fmt.Sprintf("Getting balances for %d nodes", len(nodes)))

	var hash types.Hash
	if h < 50 { // for testing
		hash = types.NewHash([]byte{})
	} else {
		chainflipHeight, err := getMatchingBlock(o.MLS.Ctx, o.Node, o.MLS.NodeAggregator, int64(h))
		if err != nil {
			o.MLS.Logger.Info("error getting matching block", err)
			return nil, nil, err
		}

		hash, err = o.Node.RPC.Chain.GetBlockHash(uint64(chainflipHeight))
		if err != nil {
			return nil, nil, err
		}
	}

	balances := []*big.Int{}
	for _, node := range nodes {
		o.MLS.Logger.Info(fmt.Sprintf("Getting balance for node %x", node))
		account, err := flip.GetAccount(o.Node.RPC.State, hash, node)
		if err != nil {
			return nil, nil, err
		}

		o.MLS.Logger.Info(fmt.Sprintf("Node %x has balance %s", node, account.Balance.Int.String()))
		balance := account.Balance.Int

		o.MLS.Logger.Info(fmt.Sprintf("Getting pending redemption for node %x", node))

		pendingRedemption, err := o.Gateway.GetPendingRedemption(&bind.CallOpts{BlockNumber: big.NewInt(int64(h))}, node)
		if err != nil {
			return nil, nil, err
		}

		o.MLS.Logger.Info(fmt.Sprintf("Node %x has pending redemption %s", node, pendingRedemption.Amount.String()))

		balance.Add(balance, pendingRedemption.Amount)

		balances = append(balances, balance)
	}

	o.MLS.Logger.Info(fmt.Sprintf("Got balances for %d nodes", len(nodes)))
	return balances, nodes, nil
}

// needed to complete interfect, unused
func (o *Oracle) GetBalances(h uint64) (*big.Int, error) {
	return nil, nil
}

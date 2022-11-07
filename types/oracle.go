package types

import (
  "math/big"
  "fmt"
  "math"

  "github.com/thunderhead-labs/mls/models"
  mTypes "github.com/thunderhead-labs/mls/types"

  "github.com/centrifuge/go-substrate-rpc-client"
  substrateTypes "github.com/centrifuge/go-substrate-rpc-client/types"

  "github.com/thunderhead-labs/stflip/contracts/erc20"

  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"
)

type OracleConfig struct {
  ApiURL string `json:"api_url"`
  NodeURL string `json:"node_url"`
  FlipAddress string `json:"flip_address"`
}

type Oracle struct {
  MLS *mTypes.MLS
  Node *gsrpc.SubstrateAPI
  Config *OracleConfig
  FlipContract *erc20.Erc20
  ChainflipIndexer *ChainflipIndexer
}

func NewOracle(mls *mTypes.MLS, config *OracleConfig) (*Oracle, error) {
  node, err := gsrpc.NewSubstrateAPI(config.NodeURL)
  if err != nil {
    return nil, err
  }

  flip, err := erc20.NewErc20(common.HexToAddress(config.FlipAddress), mls.PrimaryNode)
  if err != nil {
    return nil, err
  }

  return &Oracle {
    MLS: mls,
    Node: node,
    Config: config,
    FlipContract: flip,
  }, nil
}

func getTimestamp(block substrateTypes.Block) (uint64, error) {
  // iterate through the extrinsics and find the timestamp
  for _, extrinsic := range block.Extrinsics {
    fmt.Println(extrinsic)
    // if extrinsic.Method == "timestamp.set" {
      // timestamp := new(big.Int)
      // timestamp.SetBytes(extrinsic.Args[0].([]byte))
      // return timestamp.Int64(), nil
    // }
  }
  return 0, nil
}

// return the chainflip block with a timestamp closest to the ethereum block
func (o *Oracle) GetMatchingBlock(ethereumBlock int64) (uint64, error) {
  // get the timestamp of the ethereum block

  block, err := o.MLS.PrimaryNode.BlockByNumber(o.MLS.Ctx, big.NewInt(ethereumBlock))
  if err != nil {
    return 0, err
  }

  timestamp := block.Time()

  latestBlockHash, err := o.Node.RPC.Chain.GetBlockHashLatest()
  latest, err := o.Node.RPC.Chain.GetBlock(latestBlockHash)
  if err != nil {
    return 0, err
  }

  latestBlockNumber := float64(latest.Block.Header.Number)
  previousBlockNumber := uint64(math.Min(latestBlockNumber - 10000, 0))

  previousBlockHash, err:= o.Node.RPC.Chain.GetBlockHash(previousBlockNumber)
  if err != nil {
    return 0, err
  }

  previousBlock, err := o.Node.RPC.Chain.GetBlock(previousBlockHash)
  if err != nil {
    return 0, err
  }

  previousTimestamp, err := getTimestamp(previousBlock.Block)
  if err != nil {
    return 0, err
  }

  latestTimestamp, err := getTimestamp(latest.Block)
  if err != nil {
    return 0, err
  }

  avgBlockTime := (latestTimestamp - previousTimestamp) / 10000

  // get a block with a timestamp within 60 seconds of the ethereum block
  for {
    t, err := getTimestamp(previousBlock.Block)
    if err != nil {
      return 0, err
    }

    estimation := uint64(previousBlock.Block.Header.Number) + (timestamp - t) / avgBlockTime

    blockHash, err := o.Node.RPC.Chain.GetBlockHash(estimation)
    if err != nil {
      return 0, err
    }

    block, err := o.Node.RPC.Chain.GetBlock(blockHash)
    if err != nil {
      return 0, err
    }

    t, err = getTimestamp(block.Block)
    if err != nil {
      return 0, err
    }

    if math.Abs(float64(t) - float64(timestamp)) < 60 {
      return estimation, nil
    } else {
      previousBlock = block
      continue
    }
  }
}

func (o *Oracle) GetBalances(height int64) (*big.Int, error) {
  callOpts := &bind.CallOpts{
    Pending: false,
    From: common.Address{},
    BlockNumber: big.NewInt(height),
    Context: o.MLS.Ctx,
  }
  balance := new(big.Int)

  holders, err := models.Holders().All(o.MLS.Ctx, o.MLS.DB)
  if err != nil {
    return nil, err
  }

  for _, holder := range holders {
    holderBalance, err := o.FlipContract.BalanceOf(callOpts, common.HexToAddress(holder.Address.String))
    if err != nil {
      return nil, err
    }

    balance.Add(balance, holderBalance)
  }

  nodes, err := models.Nodes().All(o.MLS.Ctx, o.MLS.DB)
  if err != nil {
    return nil, err
  }

  chainflipHeight, err := o.GetMatchingBlock(height)
  if err != nil {
    return nil, err
  }

  for _, node := range nodes {
    nodeBalance, err := o.ChainflipIndexer.GetBalance(node.Address.String, height, chainflipHeight)
    if err != nil {
      return nil, err
    }

    balance.Add(balance, nodeBalance)
  }

  return balance, nil
}

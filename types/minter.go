package types

import (
  "math/big"
  "fmt"

  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/crypto"
  "github.com/ethereum/go-ethereum"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"

  "github.com/thunderhead-labs/mls/types"
  "github.com/thunderhead-labs/mls/utils"
)

type MinterConfig struct {}

type Minter struct {
  MLS *types.MLS
  Config *MinterConfig
}

func NewMinter(config *MinterConfig) *Minter {
  return &Minter{
    Config: config,
  }
}

func (m *Minter) Initialize(mls *types.MLS) error {
  m.MLS = mls
  return nil
}

// this updates the state's underlying for all the mints since the last rebase
func (m *Minter) GetMints(height uint64) error {
  var state types.State
  if err := m.MLS.CurrentTx.First(&state, 1).Error; err != nil {
    return err
  }

  underlying := big.Int(state.Underlying)

  eventSignature := []byte("Mint(address,uint256)")
  eventHash := crypto.Keccak256Hash(eventSignature)

  contractAddress := common.HexToAddress(m.MLS.Config.MLSAddress)

  query := ethereum.FilterQuery{
    FromBlock: big.NewInt(state.Height),
    ToBlock: big.NewInt(int64(height)),
    Addresses: []common.Address{contractAddress},
    Topics: [][]common.Hash{
      []common.Hash{eventHash},
    },
  }

  m.MLS.Logger.Info(fmt.Sprintf("querying for mints from %d to %d", state.Height, height))
  logs, err := m.MLS.PrimaryNode.FilterLogs(m.MLS.Ctx, query)
  if err != nil {
    m.MLS.Logger.Fatal(err)
  }

  m.MLS.Logger.Info(fmt.Sprintf("Found %d mints between %d and %d", len(logs), state.Height, height))

  for _, vLog := range logs {
    event, err := m.MLS.MLSContract.ParseMint(vLog)
    if err != nil {
      m.MLS.Logger.Fatal(err)
    }

    // get txhash of mint
    m.MLS.Logger.Info(fmt.Sprintf("Mint event: %v", vLog.TxHash.Hex()))

    callOpts := &bind.CallOpts{
      Pending: false,
      From: common.Address{},
      BlockNumber: big.NewInt(int64(vLog.BlockNumber)),
      Context: m.MLS.Ctx,
    }

    amount, err := m.MLS.MLSContract.FragmentToYam(callOpts, event.Amount)
    if err != nil {
      m.MLS.Logger.Fatal(err)
    }

    underlying.Add(&underlying, amount)
  }

  state.Underlying = utils.BigInt(underlying)

  if err = m.MLS.CurrentTx.Save(&state).Error; err != nil {
    return err
  }

  m.MLS.Logger.Info(fmt.Sprintf("Updated underlying to %s", underlying.String()))
  
  return nil
}

func (m *Minter) ConfirmMints(height uint64) (*big.Int, error) {
  return big.NewInt(0), nil
}

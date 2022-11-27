package types

import (
  "math/big"
  "fmt"

  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/crypto"
  "github.com/ethereum/go-ethereum"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"

  "github.com/thunderhead-labs/mls/models"
  "github.com/thunderhead-labs/mls/types"

  "github.com/volatiletech/sqlboiler/v4/boil"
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
  state, err := models.States().One(m.MLS.Ctx, m.MLS.CurrentTx)
  if err != nil {
    return err
  }

  underlying := new(big.Int)
  underlying.SetString(state.Underlying, 10)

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

    underlying.Add(underlying, amount)
  }

  state.Underlying = underlying.String()
  _, err = state.Update(m.MLS.Ctx, m.MLS.CurrentTx, boil.Infer())
  if err != nil {
    return err
  }
  
  return nil
}

func (m *Minter) ConfirmMints(height uint64) (*big.Int, error) {
  return big.NewInt(0), nil
}

package types

import (
  "math/big"
  "fmt"

  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"
  "github.com/ethereum/go-ethereum/crypto"
  "github.com/ethereum/go-ethereum"

  "github.com/thunderhead-labs/mls/models"
  "github.com/thunderhead-labs/mls/types"

  "github.com/volatiletech/sqlboiler/v4/boil"
  burnerContract "github.com/thunderhead-labs/stflip/contracts/burner"
)

type BurnerConfig struct {
  BurnerAddress string `json:"burner_address"`
}

type Burner struct {
  MLS *types.MLS
  BurnerContract *burnerContract.Burner
  Config *BurnerConfig
}

func NewBurner(config *BurnerConfig) *Burner {
  return &Burner {
    Config: config,
  }
}

func (b *Burner) Initialize(mls *types.MLS) error {
  burnerAddress := common.HexToAddress(b.Config.BurnerAddress)
  burnerContract, err := burnerContract.NewBurner(burnerAddress, mls.PrimaryNode)
  if err != nil {
    return err
  }
  b.BurnerContract = burnerContract
  b.MLS = mls

  return nil
}

func (b *Burner) Validate(height uint64) error {
  callOpts := &bind.CallOpts{
    Pending: false,
    From: common.Address{},
    BlockNumber: big.NewInt(int64(height)),
    Context: b.MLS.Ctx,
  }

  // verify that the BurnerAddress is the same as the Burner on the MLSContract
  burner, err := b.MLS.MLSContract.Burner(callOpts)
  if err != nil {
    return err
  }

  if burner.Hex() != b.Config.BurnerAddress {
    return fmt.Errorf("BurnerAddress does not match the Burner on the MLSContract. BurnerAddress: %s, MLSContract.Burner: %s", b.Config.BurnerAddress, burner.Hex())
  }

  return nil
}

func (b *Burner) GetBurns(height uint64) error {
  return nil
}

func (b *Burner) ConfirmBurns(height uint64) (*big.Int, error) {
  err := b.Validate(height)

  if err != nil {
    return nil, err
  }

  state, err := models.States().One(b.MLS.Ctx, b.MLS.CurrentTx)
  if err != nil {
    return nil, err
  }

  underlying := new(big.Int)
  underlying.SetString(state.Underlying, 10)

  eventSignature := []byte("Burn(address,uint256,address)")
  eventHash := crypto.Keccak256Hash(eventSignature)

  contractAddress := common.HexToAddress(b.MLS.Config.MLSAddress)

  query := ethereum.FilterQuery{
    FromBlock: big.NewInt(state.Height),
    ToBlock: big.NewInt(int64(height)),
    Addresses: []common.Address{contractAddress},
    Topics: [][]common.Hash{
      []common.Hash{eventHash},
    },
  }

  b.MLS.Logger.Info(fmt.Sprintf("querying for burns from %d to %d", state.Height, height))
  logs, err := b.MLS.PrimaryNode.FilterLogs(b.MLS.Ctx, query)
  if err != nil {
    b.MLS.Logger.Fatal(err)
  }

  b.MLS.Logger.Info(fmt.Sprintf("Found %d burns between %d and %d", len(logs), state.Height, height))

  for _, vLog := range logs {
    event, err := b.MLS.MLSContract.ParseBurn(vLog)
    if err != nil {
      b.MLS.Logger.Fatal(err)
    }

    // get txhash of burn
    b.MLS.Logger.Info(fmt.Sprintf("Burn event: %v", vLog.TxHash.Hex()))

    callOpts := &bind.CallOpts{
      Pending: false,
      From: common.Address{},
      BlockNumber: big.NewInt(int64(vLog.BlockNumber)),
      Context: b.MLS.Ctx,
    }

    amount, err := b.MLS.MLSContract.FragmentToYam(callOpts, event.Amount)
    if err != nil {
      b.MLS.Logger.Fatal(err)
    }

    underlying.Sub(underlying, amount)
  }

  state.Underlying = underlying.String()
  _, err = state.Update(b.MLS.Ctx, b.MLS.CurrentTx, boil.Infer())
  if err != nil {
    return nil, err
  }

  state.Underlying = underlying.String()
  _, err = state.Update(b.MLS.Ctx, b.MLS.CurrentTx, boil.Infer())
  if err != nil {
    return nil, err
  }

  callOpts := &bind.CallOpts{
    Pending: false,
    From: common.Address{},
    BlockNumber: big.NewInt(int64(height)),
    Context: b.MLS.Ctx,
  }

  totalPendingBurns, err := b.BurnerContract.TotalPendingBurns(callOpts)
  if err != nil {
    return nil, err
  }

  return totalPendingBurns, nil
}

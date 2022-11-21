package types

import (
  "math/big"
  "fmt"

  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"

  "github.com/thunderhead-labs/mls/models"
  "github.com/thunderhead-labs/mls/types"

  "github.com/volatiletech/sqlboiler/v4/boil"
  burnerContract "github.com/thunderhead-labs/stflip/contracts/burner"
)

type BurnerConfig struct {
  BurnerAddress string
}

type Burner struct {
  MLS *types.MLS
  BurnerContract *burnerContract.Burner
  BurnerConfig *BurnerConfig
}

func NewBurner(mls *types.MLS, config *BurnerConfig) *Burner {
  return &Burner {
    MLS: mls,
    BurnerConfig: config,
  }
}

func (b *Burner) Initialize() error {
  burnerAddress := common.HexToAddress(b.BurnerConfig.BurnerAddress)
  burnerContract, err := burnerContract.NewBurner(burnerAddress, b.MLS.PrimaryNode)
  if err != nil {
    return err
  }
  b.BurnerContract = burnerContract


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

  if burner.Hex() != b.BurnerConfig.BurnerAddress {
    return fmt.Errorf("BurnerAddress does not match the Burner on the MLSContract")
  }

  return nil
}

func (b *Burner) GetBurns(height uint64) error {
  return nil
}

func (b *Burner) ConfirmBurns(height uint64) (*big.Int, error) {
  callOpts := &bind.CallOpts{
    Pending: false,
    From: common.Address{},
    BlockNumber: big.NewInt(int64(height)),
    Context: b.MLS.Ctx,
  }

  err := b.Validate(height)

  if err != nil {
    return nil, err
  }

  state, err := models.States().One(b.MLS.Ctx, b.MLS.DB)
  if err != nil {
    return nil, err
  }

  underlying := new(big.Int)
  underlying.SetString(state.Underlying, 10)

  totalPendingBurns, err := b.BurnerContract.TotalPendingBurns(callOpts)
  if err != nil {
    return nil, err
  }

  underlying.Sub(underlying, totalPendingBurns)

  state.Underlying = underlying.String()
  _, err = state.Update(b.MLS.Ctx, b.MLS.DB, boil.Infer())
  if err != nil {
    return nil, err
  }

  return totalPendingBurns, nil
}

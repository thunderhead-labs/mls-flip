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

  state, err := models.States().One(b.MLS.Ctx, b.MLS.CurrentTx)
  if err != nil {
    return nil, err
  }

  underlying := new(big.Int)
  underlying.SetString(state.Underlying, 10)

  totalPendingBurns, err := b.BurnerContract.TotalPendingBurns(callOpts)
  if err != nil {
    return nil, err
  }

  u, err := b.MLS.MLSContract.FragmentToYam(callOpts, totalPendingBurns)
  if err != nil {
    return nil, err
  }

  b.MLS.Logger.Info("Burner: ConfirmBurns", "height", height, "totalPendingBurns", totalPendingBurns, "u", u)
  underlying.Sub(underlying, u)

  state.Underlying = underlying.String()
  _, err = state.Update(b.MLS.Ctx, b.MLS.CurrentTx, boil.Infer())
  if err != nil {
    return nil, err
  }

  return totalPendingBurns, nil
}

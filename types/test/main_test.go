package test

import (
  "testing"
  "context"
  "math/big"
  
  "github.com/ethereum/go-ethereum/accounts/abi/bind"
  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/crypto"

  "github.com/thunderhead-labs/stflip/types"

  "github.com/thunderhead-labs/mls/models"
  "github.com/thunderhead-labs/mls/test"
  mTypes "github.com/thunderhead-labs/mls/types"
)

func TestMain(t *testing.T) {
  ctx := context.Background()

  // run subtests
  config, err := test.SetupTestMLSEnvironment(ctx)
  if err != nil {
    t.Fatal(err)
  }

  logger := test.NewTestLogger(t)
  m := mTypes.NewMLS(ctx, config, logger, nil, nil, nil)
  m.InitializeState()
  
  auth := bind.NewKeyedTransactor(m.RebaserKey)
  auth.Context = ctx

  publicKey := m.RebaserKey.PublicKey
  // convert to address
  rebaserAddress := crypto.PubkeyToAddress(publicKey)

  t.Run("TestMinter", func(t *testing.T) {
    tx, err := m.MLSContract.Mint(auth, rebaserAddress, new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil))
    if err != nil {
      t.Fatal(err)
    }

    _, err = bind.WaitMined(ctx, m.PrimaryNode, tx)
    if err != nil {
      t.Fatal(err)
    }

    state, err := models.States().One(m.Ctx, m.DB)
    if err != nil {
      t.Fatal(err)
    }

    if state.Underlying != "0" {
      t.Fatal("expected underlying to be 0")
    }

    minter := types.NewMinter(m, nil)
    m.Minter = minter

    r, _ := m.PrimaryNode.TransactionReceipt(ctx, tx.Hash())
    height := r.BlockNumber.Uint64()

    err = minter.GetMints(height)
    _, _ = minter.ConfirmMints(height)

    if err != nil {
      t.Fatal(err)
    }

    state, err = models.States().One(m.Ctx, m.DB)
    if err != nil {
      t.Fatal(err)
    }

    if state.Underlying != "1000000000000000000000000" {
      t.Fatal("expected underlying to be 1000000000000000000000000")
    }
  })

  t.Run("TestBurner", func(t *testing.T) {
    _, burnerAddress, err := InitializeBurnerContracts(m.PrimaryNode, common.HexToAddress(config.MLSAddress))
    t.Log("burner", burnerAddress.Hex())
    

    tx, err := m.MLSContract.SetBurner(auth, burnerAddress)
    if err != nil {
      t.Fatal(err)
    }

    _, err = bind.WaitMined(ctx, m.PrimaryNode, tx)
    if err != nil {
      t.Fatal(err)
    }

    BurnerConfig := types.BurnerConfig{
      BurnerAddress: burnerAddress.Hex(),
    }

    b := types.NewBurner(m, &BurnerConfig)
    m.Burner = b

    err = b.Initialize()

    tx, err = m.MLSContract.Approve(auth, burnerAddress, new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil))
    if err != nil {
      t.Fatal(err)
    }

    _, err = bind.WaitMined(ctx, m.PrimaryNode, tx)
    if err != nil {
      t.Fatal(err)
    }

    tx, err = b.BurnerContract.Burn(auth, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
    if err != nil {
      t.Fatal(err)
    }

    _, err = bind.WaitMined(ctx, m.PrimaryNode, tx)
    if err != nil {
      t.Fatal(err)
    }

    r, _ := m.PrimaryNode.TransactionReceipt(ctx, tx.Hash())
    height := r.BlockNumber.Uint64()

    err = b.Validate(height)
    if err != nil {
      t.Fatal(err)
    }

    pendingBurns, err := b.ConfirmBurns(height)
    if err != nil {
      t.Fatal(err)
    }

    if pendingBurns.Cmp(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)) != 0 {
      t.Fatal("pendingBurns != 10^18")
    }
  })
  
  return
}

package test

import (
  "testing"
  "context"
  "math/big"
  
  "github.com/ethereum/go-ethereum/accounts/abi/bind"
  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/crypto"

  "github.com/thunderhead-labs/stflip/types"

  "github.com/thunderhead-labs/mls/test"
  mTypes "github.com/thunderhead-labs/mls/types"
)

func TestMain(t *testing.T) {
  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()

  // run subtests
  config, err := test.SetupTestMLSEnvironment(ctx)
  if err != nil {
    t.Fatal(err)
  }

  minter := types.NewMinter(&types.MinterConfig{})
  burner := types.NewBurner(&types.BurnerConfig{})
  oracle := types.NewOracle(&types.OracleConfig{
    NodeURL: "wss://perseverance-rpc.chainflip.io",
    ApiURL: "http://localhost:8080",
  })

  logger := test.NewTestLogger(t)
  m := mTypes.NewMLS(ctx, config, logger, minter, burner, oracle)
  m.InitializeState()

  tx := m.DB.Begin()
  if tx.Error != nil {
    t.Fatal(tx.Error)
  }

  m.CurrentTx = tx
  
  auth := bind.NewKeyedTransactor(m.RebaserKey)
  auth.Context = ctx

  publicKey := m.RebaserKey.PublicKey
  // convert to address
  rebaserAddress := crypto.PubkeyToAddress(publicKey)

  // deploy burner and flip (erc20)
  flipAddress, burnerAddress, err := InitializeBurnerContracts(m.PrimaryNode, common.HexToAddress(config.MLSAddress))

  oracle.Config.FlipAddress = flipAddress.Hex()
  burner.Config.BurnerAddress = burnerAddress.Hex()

  t.Run("TestMinter", func(t *testing.T) {
    err := minter.Initialize(m)
    if err != nil {
      t.Fatal(err)
    }

    tx, err := m.MLSContract.Mint(auth, rebaserAddress, new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil))
    if err != nil {
      t.Fatal(err)
    }

    _, err = bind.WaitMined(ctx, m.PrimaryNode, tx)
    if err != nil {
      t.Fatal(err)
    }

    r, _ := m.PrimaryNode.TransactionReceipt(ctx, tx.Hash())
    height := r.BlockNumber.Uint64()

    err = minter.GetMints(height)
    _, _ = minter.ConfirmMints(height)

    if err != nil {
      t.Fatal(err)
    }

    var state mTypes.State
    if err := m.CurrentTx.First(&state).Error; err != nil {
      t.Fatal(err)
    }

    b := big.Int(state.Underlying)
    if b.String() != "1000000000000000000000000000000" {
      t.Fatal("expected underlying to be 1000000000000000000000000000000, got", b.String())
    }
  })

  t.Run("TestBurner", func(t *testing.T) {
    err := burner.Initialize(m)
    if err != nil {
      t.Fatal(err)
    }

    tx, err := m.MLSContract.SetBurner(auth, burnerAddress)
    if err != nil {
      t.Fatal(err)
    }

    _, err = bind.WaitMined(ctx, m.PrimaryNode, tx)
    if err != nil {
      t.Fatal(err)
    }

    tx, err = m.MLSContract.Approve(auth, burnerAddress, new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil))
    if err != nil {
      t.Fatal(err)
    }

    _, err = bind.WaitMined(ctx, m.PrimaryNode, tx)
    if err != nil {
      t.Fatal(err)
    }

    tx, err = burner.BurnerContract.Burn(auth, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
    if err != nil {
      t.Fatal(err)
    }

    _, err = bind.WaitMined(ctx, m.PrimaryNode, tx)
    if err != nil {
      t.Fatal(err)
    }

    r, _ := m.PrimaryNode.TransactionReceipt(ctx, tx.Hash())
    height := r.BlockNumber.Uint64()

    err = burner.Validate(height)
    if err != nil {
      t.Fatal(err)
    }

    pendingBurns, err := burner.ConfirmBurns(height)
    if err != nil {
      t.Fatal(err)
    }

    if pendingBurns.Cmp(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)) != 0 {
      t.Fatal("pendingBurns != 10^18")
    }
  })

  t.Run("TestOracle", func(t *testing.T) {
    err := oracle.Initialize(m)
    if err != nil {
      t.Fatal(err)
    }

    CreateTestServer()

    tx, err := oracle.FlipContract.Mint(auth, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
    if err != nil {
      t.Fatal(err)
    }

    _, err = bind.WaitMined(ctx, m.PrimaryNode, tx)
    if err != nil {
      t.Fatal(err)
    }

    holder := types.Holder{
      Address: rebaserAddress.Hex(),
    }
    if err := m.CurrentTx.Create(&holder).Error; err != nil {
      t.Fatal(err)
    }

    node := types.Node{
      Address: "asdfas",
    }
    if err := m.CurrentTx.Create(&node).Error; err != nil {
      t.Fatal(err)
    }

    latestBlock, err := m.PrimaryNode.BlockByNumber(ctx, nil)
    if err != nil {
      t.Fatal(err)
    }

    height := latestBlock.Number().Uint64()

    balance, err := oracle.GetBalances(height)
    if err != nil {
      t.Fatal(err)
    }

    // balance should be 2e18
    if balance.Cmp(new(big.Int).Mul(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil), big.NewInt(2))) != 0 {
      t.Fatal("balance != 2e18", balance)
    }
  }) 
  
  if err = m.CurrentTx.Commit().Error; err != nil {
    t.Fatal(err)
  }

  cancel()
  return
}

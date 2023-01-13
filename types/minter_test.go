package types

import (
  "testing"
  "math/big"

  "github.com/thunderhead-labs/mls/test"
  mTypes "github.com/thunderhead-labs/mls/types"

  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"
)

func TestGetMints(t *testing.T) {
  m, err := test.CreateTestMLS(t, "test-get-mints")
  if err != nil {
    t.Fatal(err)
  }

  m.InitializeState()

  m.CurrentTx = m.DB.Begin()

  minter := NewMinter(&MinterConfig{})

  err = minter.Initialize(m)
  if err != nil {
    t.Fatal(err)
  }

  tx, err := m.MLSContract.Mint(auth, common.HexToAddress("0x0000000000000000000000000000000000000000"), new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil))
  if err != nil {
    t.Fatal(err)
  }

  _, err = bind.WaitMined(m.Ctx, m.PrimaryNode, tx)
  if err != nil {
    t.Fatal(err)
  }

  r, _ := m.PrimaryNode.TransactionReceipt(m.Ctx, tx.Hash())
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
}

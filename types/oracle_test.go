package types

import (
  "testing"
  "math/big"

  "github.com/thunderhead-labs/mls/test"

  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"
)

func TestGetBalances(t *testing.T) {
  m, err := test.CreateTestMLS(t, "test-get-balances")
  if err != nil {
    t.Fatal(err)
  }

  m.InitializeState()

  m.CurrentTx = m.DB.Begin()

  CreateTestServer()

  flipAddress, _, err := InitializeBurnerContracts(m.PrimaryNode, common.HexToAddress(m.Config.MLSAddress))
  if err != nil {
    t.Fatal(err)
  }

  oracle := NewOracle(&OracleConfig{
    NodeURL: "wss://perseverance-rpc.chainflip.io",
    ApiURL: "http://localhost:8080",
    FlipAddress: flipAddress.Hex(),
  })

  m.Oracle = oracle
  err = oracle.Initialize(m)
  if err != nil {
    t.Fatal(err)
  }

  tx, err := oracle.FlipContract.Mint(auth, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
  if err != nil {
    t.Fatal(err)
  }

  _, err = bind.WaitMined(m.Ctx, m.PrimaryNode, tx)
  if err != nil {
    t.Fatal(err)
  }

  holder := Holder{
    Address: test.TestAddress.Hex(),
  }
  if err := m.CurrentTx.Create(&holder).Error; err != nil {
    t.Fatal(err)
  }

  node := Node{
    Address: "asdfas",
  }
  if err := m.CurrentTx.Create(&node).Error; err != nil {
    t.Fatal(err)
  }

  latestBlock, err := m.PrimaryNode.BlockByNumber(m.Ctx, nil)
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
}

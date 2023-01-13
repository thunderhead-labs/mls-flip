package types

import (
  "testing"
  "context"
  "math/big"

  "github.com/ethereum/go-ethereum/ethclient"
  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"

  burnerContract "github.com/thunderhead-labs/stflip/contracts/burner"
  erc20Contract "github.com/thunderhead-labs/stflip/contracts/erc20"

  "github.com/thunderhead-labs/mls/test"
)

var auth, _ = test.GetTestAuth()

// Create FLIP and Burner contracts
func InitializeBurnerContracts(client *ethclient.Client, stflipAddress common.Address) (common.Address, common.Address, error) {
  flipAddress, _, _, err := erc20Contract.DeployErc20(auth, client)
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  burnerAddress, tx, _, err := burnerContract.DeployBurner(auth, client, stflipAddress, common.HexToAddress("0x0000000000000000000000000000000000000000"), flipAddress)
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  _, err = bind.WaitDeployed(context.Background(), client, tx)
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  return flipAddress, burnerAddress, nil
}

func TestConfirmBurns(t *testing.T) {
  m, err := test.CreateTestMLS(t, "test-confirm-burns")
  if err != nil {
    t.Fatal(err)
  }

  _, burnerAddress, err := InitializeBurnerContracts(m.PrimaryNode, common.HexToAddress(m.Config.MLSAddress))

  m.InitializeState()

  m.CurrentTx = m.DB.Begin()

  burner := NewBurner(&BurnerConfig{
    BurnerAddress: burnerAddress.Hex(),
  })

  err = burner.Initialize(m)
  if err != nil {
    t.Fatal(err)
  }

  _, err = m.MLSContract.SetBurner(auth, burnerAddress)
  if err != nil {
    t.Fatal(err)
  }

  _, err = m.MLSContract.Mint(auth, test.TestAddress, new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil))
  if err != nil {
    t.Fatal(err)
  }

  tx, err := m.MLSContract.Approve(auth, burnerAddress, new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil))
  if err != nil {
    t.Fatal(err)
  }

  _, err = bind.WaitMined(m.Ctx, m.PrimaryNode, tx)
  if err != nil {
    t.Fatal(err)
  }

  tx, err = burner.BurnerContract.Burn(auth, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
  if err != nil {
    t.Fatal(err)
  }

  _, err = bind.WaitMined(m.Ctx, m.PrimaryNode, tx)
  if err != nil {
    t.Fatal(err)
  }

  r, _ := m.PrimaryNode.TransactionReceipt(m.Ctx, tx.Hash())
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
}

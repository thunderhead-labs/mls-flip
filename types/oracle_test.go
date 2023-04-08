package types

import (
	"math/big"
	"testing"

	"github.com/thunderhead-labs/mls/test"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

func TestGetBalances(t *testing.T) {
	m, err := test.CreateTestMLS(t, "test-get-balances")
	if err != nil {
		t.Fatal(err)
	}

	m.InitializeState()

	m.CurrentTx = m.DB.Begin()

	CreateTestServer()

	flipAddress, _, err := InitializeBurnerContracts(m.NodeAggregator, common.HexToAddress(m.Config.MLSAddress))
	if err != nil {
		t.Fatal(err)
	}

	oracle := NewOracle(&OracleConfig{
		NodeURL:       "wss://perseverance-rpc.chainflip.io",
		ApiURL:        "http://localhost:8080",
		FlipAddress:   flipAddress.Hex(),
		OutputAddress: "",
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

	_, err = bind.WaitMined(m.Ctx, m.NodeAggregator, tx)
	if err != nil {
		t.Fatal(err)
	}

	holders := []Holder{
		{
			Address: test.TestAddress.Hex(),
		},
		{
			Address:    test.TestAddress.Hex(),
			Settlement: true,
		},
	}
	m.Config.RewardShare = 0.5

	if err := m.CurrentTx.Create(&holders).Error; err != nil {
		t.Fatal(err)
	}

	node := Node{
		Address: "asdfas",
	}
	if err := m.CurrentTx.Create(&node).Error; err != nil {
		t.Fatal(err)
	}

	latestBlock, err := m.NodeAggregator.BlockByNumber(m.Ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	height := latestBlock.Number().Uint64()

	balance, err := oracle.GetBalances(height)
	if err != nil {
		t.Fatal(err)
	}

	if balance.Cmp(new(big.Int).Mul(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil), big.NewInt(3))) != 0 {
		t.Fatal("balance != 3e18", balance)
	}
}

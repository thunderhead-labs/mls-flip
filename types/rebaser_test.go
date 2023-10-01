package types

import (
	"context"
	"fmt"
	"math/big"
	"testing"

	"github.com/thunderhead-labs/mls-flip/contracts/testrebaser"

	"github.com/thunderhead-labs/mls/test"
)

var auth, _ = test.GetTestAuth()

// Create Rebaser contract
func TestRebase(t *testing.T) {
	m, err := test.CreateTestMLS(t, "test-rebase")
	if err != nil {
		t.Fatal(err)
	}

	addresses := make([][32]byte, 3)

	// generate addresses with 3 byteaddresses (e.g. 0x00000000000000)
	for i := 0; i < 3; i++ {
		a := [32]byte{byte(i), 0, 0, 0, 0, 0, 0, 0, 0, 0}
		addresses[i] = a
	}

	testOracle := test.NewOracle(m, &test.OracleConfig{
		CreatedPerBlock: new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
	})

	testOracle.Addresses = addresses

	m.Oracle = testOracle

	m.Burner = test.NewBurner(m, &test.BurnerConfig{
		BurnedPerBlock: big.NewInt(0),
	})

	m.Minter = test.NewMinter(m, &test.MinterConfig{
		MintedPerBlock: big.NewInt(0),
	})

	m.InitializeState()

	m.CurrentTx = m.DB.Begin()

	r, _, tr, err := testrebaser.DeployTestrebaser(auth, m.NodeAggregator)

	rebaser := NewRebaser(&RebaserConfig{
		RebaserAddress: r.Hex(),
	})

	err = rebaser.Initialize(m)
	if err != nil {
		t.Fatal(err)
	}

	amt := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	amt.Mul(amt, big.NewInt(2))

	_, err = m.MLSContract.Mint(auth, test.TestAddress, amt)
	if err != nil {
		t.Fatal(err)
	}

	height, err := m.NodeAggregator.BlockNumber(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	err = rebaser.Rebase(height)
	if err != nil {
		t.Fatal(err)
	}

	for i, address := range addresses {
		a, err := tr.Addresses(nil, big.NewInt(int64(i)))
		if err != nil {
			t.Fatal(err)
		}

		if a != address {
			t.Fatal("address does not match")
		}

		amount, err := tr.ValidatorBalances(nil, big.NewInt(int64(i)))
		if err != nil {
			t.Fatal(err)
		}

		if amount.String() != new(big.Int).Mul(big.NewInt(int64(height)), m.Oracle.(*test.TestOracle).OracleConfig.CreatedPerBlock).String() {
			t.Fatal(fmt.Sprintf("amount does not match, %v, %v", amount, new(big.Int).Mul(big.NewInt(int64(height)), m.Oracle.(*test.TestOracle).OracleConfig.CreatedPerBlock)))
		}
	}

	epoch, err := tr.Epoch(nil)
	if err != nil {
		t.Fatal(err)
	}

	if epoch.Cmp(big.NewInt(0)) != 0 {
		t.Fatal("epoch does not match")
	}

	takeFee, err := tr.TakeFee(nil)
	if err != nil {
		t.Fatal(err)
	}

	if !takeFee {
		t.Fatal("takeFee does not match")
	}
}

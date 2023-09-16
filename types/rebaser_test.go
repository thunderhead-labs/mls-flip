package types

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	burnerContract "github.com/thunderhead-labs/mls-flip/contracts/burner"
	proxyContract "github.com/thunderhead-labs/mls-flip/contracts/erc1967proxy"
	erc20 "github.com/thunderhead-labs/mls-flip/contracts/erc20"
	rebaserContract "github.com/thunderhead-labs/mls-flip/contracts/rebaser"

	"github.com/thunderhead-labs/mls/test"
	mTypes "github.com/thunderhead-labs/mls/types"
	"github.com/thunderhead-labs/mls/utils"
)

// Create Rebaser contract
func InitializeRebaserContracts(client *utils.Client, stflipAddress common.Address, burnerAddress common.Address, flipAddress common.Address) (common.Address, error) {
	rebaserAddress, tx, _, err := rebaserContract.DeployRebaser(auth, client)
	if err != nil {
		return common.Address{}, err
	}

	_, err = bind.WaitDeployed(context.Background(), client, tx)
	if err != nil {
		return common.Address{}, err
	}

	p, tx, _, err := proxyContract.DeployErc1967proxy(auth, client, rebaserAddress, []byte{})
	if err != nil {
		return common.Address{}, err
	}

	_, err = bind.WaitDeployed(context.Background(), client, tx)
	if err != nil {
		return common.Address{}, err
	}

	rebaser, err := rebaserContract.NewRebaser(p, client)
	if err != nil {
		return common.Address{}, err
	}

	null := common.HexToAddress("0x0000000000000000000000000000000000000000")

	addresses := [8]common.Address{
		flipAddress,
		burnerAddress,
		null,
		null,
		null,
		stflipAddress,
		null,
		null,
	}

	tx, err = rebaser.Initialize(auth, addresses, big.NewInt(0), big.NewInt(1000000000), big.NewInt(1000000000), big.NewInt(0))
	if err != nil {
		return common.Address{}, err
	}

	_, err = bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		return common.Address{}, err
	}

	return rebaserAddress, nil
}

func TestRebase(t *testing.T) {
	m, err := test.CreateTestMLS(t, "test-rebase")
	if err != nil {
		t.Fatal(err)
	}

	m.Oracle = test.NewOracle(m, &test.OracleConfig{
		CreatedPerBlock: new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
	})

	m.Burner = test.NewBurner(m, &test.BurnerConfig{
		BurnedPerBlock: big.NewInt(0),
	})

	m.Minter = test.NewMinter(m, &test.MinterConfig{
		MintedPerBlock: big.NewInt(0),
	})

	flipAddress, burnerAddress, err := InitializeBurnerContracts(m.NodeAggregator, common.HexToAddress(m.Config.MLSAddress))
	if err != nil {
		t.Fatal(err)
	}

	flip, err := erc20.NewErc20(flipAddress, m.NodeAggregator)
	if err != nil {
		t.Fatal(err)
	}

	burner, err := burnerContract.NewBurner(burnerAddress, m.NodeAggregator)
	if err != nil {
		t.Fatal(err)
	}

	rebaserAddress, err := InitializeRebaserContracts(m.NodeAggregator, common.HexToAddress(m.Config.MLSAddress), burnerAddress, flipAddress)
	if err != nil {
		t.Fatal(err)
	}

	_, err = m.MLSContract.SetRebaser(auth, rebaserAddress)
	if err != nil {
		t.Fatal(err)
	}

	m.InitializeState()

	m.CurrentTx = m.DB.Begin()

	rebaser := NewRebaser(&RebaserConfig{
		RebaserAddress: rebaserAddress.Hex(),
	})

	err = rebaser.Initialize(m)
	if err != nil {
		t.Fatal(err)
	}

	_, err = m.MLSContract.SetBurner(auth, burnerAddress)
	if err != nil {
		t.Fatal(err)
	}

	amt := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	amt.Mul(amt, big.NewInt(2))

	_, err = m.MLSContract.Mint(auth, test.TestAddress, amt)
	if err != nil {
		t.Fatal(err)
	}

	tx, err := m.MLSContract.Approve(auth, burnerAddress, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
	if err != nil {
		t.Fatal(err)
	}

	_, err = bind.WaitMined(m.Ctx, m.NodeAggregator, tx)
	if err != nil {
		t.Fatal(err)
	}

	burnAmt := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	amt.Sub(amt, burnAmt)
	underlying := new(big.Int).Exp(big.NewInt(10), big.NewInt(6), nil)
	underlying.Mul(underlying, amt)

	var state mTypes.State
	if err := m.CurrentTx.First(&state).Error; err != nil {
		t.Fatal(err)
	}
	state.Underlying = utils.BigInt(*underlying)
	if err = m.CurrentTx.Save(&state).Error; err != nil {
		t.Fatal(err)
	}

	_, err = burner.Burn(auth, burnAmt)
	if err != nil {
		t.Fatal(err)
	}

	tx, err = flip.Mint(auth, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
	if err != nil {
		t.Fatal(err)
	}

	_, err = bind.WaitMined(m.Ctx, m.NodeAggregator, tx)
	if err != nil {
		t.Fatal(err)
	}

	r, _ := m.NodeAggregator.TransactionReceipt(m.Ctx, tx.Hash())
	height := r.BlockNumber.Uint64()

	err = rebaser.Rebase(height)
	if err != nil {
		t.Fatal(err)
	}

	supply, err := m.MLSContract.YamsScalingFactor(nil)
	if err != nil {
		t.Fatal(err)
	}

	expected := big.NewInt(0)

	bal, _ := m.Oracle.GetBalances(height)
	expected.Add(expected, bal)

	if supply.String() != expected.String() {
		pendingBurns, err := burner.TotalPendingBurns(nil)
		if err != nil {
			t.Fatal(err)
		}

		decimals := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)

		pendingBurns.Div(pendingBurns, decimals)

		outputBalance, err := flip.BalanceOf(nil, test.TestAddress)
		if err != nil {
			t.Fatal(err)
		}

		outputBalance.Div(outputBalance, decimals)

		t.Logf("Pending burns %s. Output balance %s.", pendingBurns.String(), outputBalance.String())

		t.Fatalf("Expected %s, got %s", expected.String(), supply.String())
	}
}

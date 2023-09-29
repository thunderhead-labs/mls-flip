package types

import (
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"github.com/thunderhead-labs/mls/types"

	rebaserContract "github.com/thunderhead-labs/mls-flip/contracts/rebaser"
)

const GasLimit = 500000

type RebaserConfig struct {
	RebaserAddress string `json:"rebaser_address"`
}

type Rebaser struct {
	MLS             *types.MLS
	Config          *RebaserConfig
	RebaserContract *rebaserContract.Rebaser
}

func NewRebaser(config *RebaserConfig) *Rebaser {
	return &Rebaser{
		Config: config,
	}
}

func (r *Rebaser) Initialize(mls *types.MLS) error {
	rebaserAddress := common.HexToAddress(r.Config.RebaserAddress)
	rebaserContract, err := rebaserContract.NewRebaser(rebaserAddress, mls.NodeAggregator)
	if err != nil {
		return err
	}

	r.RebaserContract = rebaserContract
	r.MLS = mls

	return nil
}

func (r *Rebaser) Rebase(height uint64) error {
	err := r.MLS.Minter.GetMints(height)
	if err != nil {
		return err
	}

	pendingMints, err := r.MLS.Minter.ConfirmMints(height)
	if err != nil {
		return err
	}

	err = r.MLS.Burner.GetBurns(height)
	if err != nil {
		return err
	}

	pendingBurns, err := r.MLS.Burner.ConfirmBurns(height)
	if err != nil {
		return err
	}

	balances, addresses, err := r.MLS.Oracle.GetAllBalances(height)
	if err != nil {
		return err
	}

	var state types.State
	if err := r.MLS.CurrentTx.First(&state).Error; err != nil {
		r.MLS.Logger.Fatal(err)
	}

	contractUnderlying, err := r.MLS.MLSContract.InitSupply(&bind.CallOpts{
		BlockNumber: big.NewInt(int64(height)),
		From:        common.HexToAddress("0x0000000000000000000000000000000000000000"),
		Context:     r.MLS.Ctx,
	})
	if err != nil {
		return err
	}

	if contractUnderlying.Int64() == 0 {
		r.MLS.Logger.Info("Contract underlying is 0, skipping rebase")
		return nil
	}

	b := big.Int(state.Underlying)

	// verify contract underlying matches state underlying state.Underlying == contractUnderlying.String()
	if b.String() != contractUnderlying.String() {
		r.MLS.Logger.Fatal(fmt.Sprintf("Contract underlying %s does not match state underlying %s, skipping rebase", contractUnderlying.String(), b.String()))
	}

	auth, err := bind.NewKeyedTransactorWithChainID(r.MLS.RebaserKey, big.NewInt(r.MLS.Config.ChainID))
	if err != nil {
		r.MLS.Logger.Info("Error creating rebaser transactor")
		return err
	}
	auth.Context = r.MLS.Ctx

	r.MLS.Logger.Info(fmt.Sprintf("Offchain balance: %s, Epoch %v", balances, state.Epoch))

	auth.GasLimit = GasLimit
	tx, err := r.RebaserContract.Rebase(auth, big.NewInt(state.Epoch), balances, addresses, true)
	if err != nil {
		r.MLS.Logger.Info("Error setting rebase")
		return err
	}

	r.MLS.Logger.Info(fmt.Sprintf("Rebase tx sent: %s", tx.Hash().Hex()))

	decimals, err := r.MLS.MLSContract.Decimals(&bind.CallOpts{
		BlockNumber: big.NewInt(int64(height)),
		Context:     r.MLS.Ctx,
	})
	if err != nil {
		r.MLS.Logger.Info("Error getting contract decimals")
		return err
	}

	decimalsInt := new(big.Int)
	decimalsInt.Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	underlying := big.Int(state.Underlying)
	pendingMints = pendingMints.Div(pendingMints, decimalsInt)
	pendingBurns = pendingBurns.Div(pendingBurns, decimalsInt)

	formattedBalances := make([]string, len(balances))

	for i, balance := range balances {
		formattedBalances[i] = balance.Div(balance, decimalsInt).String()
	}

	r.MLS.Logger.Send(fmt.Sprintf(`Rebasing with epoch %d
Underlying: %s
Pending mints: %s
Pending burns: %s
Offchain Balance %v
Height %d
Tx Hash %s`, state.Epoch, underlying.String(), pendingMints.String(), pendingBurns.String(), formattedBalances, height, tx.Hash().Hex()))

	// wait for transaction to be mined
	_, err = bind.WaitMined(r.MLS.Ctx, r.MLS.NodeAggregator, tx)
	if err != nil {
		r.MLS.Logger.Info("Error waiting for rebase tx to be mined")
		return err
	}

	// make sure the transaction was successful
	receipt, err := r.MLS.NodeAggregator.TransactionReceipt(r.MLS.Ctx, tx.Hash())
	if err != nil {
		r.MLS.Logger.Info("Error getting rebase tx receipt")
		return err
	}

	if receipt.Status != 1 {
		r.MLS.Logger.Fatal(fmt.Sprintf("Rebase tx %s failed", tx.Hash().Hex()))
	}

	return nil
}

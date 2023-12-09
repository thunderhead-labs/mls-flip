package types

import (
	"encoding/hex"
	"encoding/json"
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
	Automatic      bool   `json:"automatic"`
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
	balances, addresses, err := r.MLS.Oracle.GetAllBalances(height)
	if err != nil {
		return err
	}

	var state types.State
	if err := r.MLS.CurrentTx.First(&state).Error; err != nil {
		r.MLS.Logger.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(r.MLS.RebaserKey, big.NewInt(r.MLS.Config.ChainID))
	if err != nil {
		r.MLS.Logger.Info("Error creating rebaser transactor")
		return err
	}
	auth.Context = r.MLS.Ctx

	balancesJSON, err := json.Marshal(balances)
	if err != nil {
		r.MLS.Logger.Info("Error marshalling balances")
		return err
	}

	hexAddresses := make([]string, len(addresses))
	for i, address := range addresses {
		hexAddresses[i] = hex.EncodeToString(address[:])
	}

	addressesJSON, err := json.Marshal(hexAddresses)
	if err != nil {
		r.MLS.Logger.Info("Error marshalling addresses")
		return err
	}

	r.MLS.Logger.Send(fmt.Sprintf(`Rebasing with epoch %d, addresses %s, balances %s, need machine confirmation`, state.Epoch, addressesJSON, balancesJSON))
	r.MLS.Logger.Info(fmt.Sprintf("Offchain balance: %s, addresses: %s, Epoch %v", balancesJSON, addressesJSON, state.Epoch))

	if !r.Config.Automatic {
		r.MLS.Logger.Info(fmt.Sprintf("Press enter to proceed"))

		// make sure transaction can be sent
		fmt.Scanf("Press enter to continue\n")
	}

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

	formattedBalances := make([]string, len(balances))

	for i, balance := range balances {
		formattedBalances[i] = balance.Div(balance, decimalsInt).String()
	}

	r.MLS.Logger.Send(fmt.Sprintf(`Rebasing with epoch %d at %s`, state.Epoch, tx.Hash().Hex()))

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

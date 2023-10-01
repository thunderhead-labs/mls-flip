package types

import (
	"math/big"

	"github.com/thunderhead-labs/mls/types"
)

type MinterConfig struct{}

type Minter struct{}

func NewMinter(config *MinterConfig) *Minter {
	return &Minter{}
}

func (m *Minter) Initialize(mls *types.MLS) error {
	return nil
}

// this updates the state's underlying for all the mints since the last rebase
func (m *Minter) GetMints(height uint64) error {
	return nil
}

func (m *Minter) ConfirmMints(height uint64) (*big.Int, error) {
	return big.NewInt(0), nil
}

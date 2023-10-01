package types

import (
	"math/big"

	"github.com/thunderhead-labs/mls/types"
)

type BurnerConfig struct{}

type Burner struct{}

func NewBurner(config *BurnerConfig) *Burner {
	return &Burner{}
}

func (b *Burner) Initialize(mls *types.MLS) error {
	return nil
}

func (b *Burner) GetBurns(height uint64) error {
	return nil
}

func (b *Burner) ConfirmBurns(height uint64) (*big.Int, error) {
	return big.NewInt(0), nil
}

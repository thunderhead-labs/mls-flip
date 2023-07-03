package flip

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Set the PER BLOCK slashing rate.
//
// # The dispatch origin of this function must be governance
//
// ## Events
//
// - [SlashingRateUpdated]
//
// ## Errors
//
// - [BadOrigin](frame_system::error::BadOrigin)
//
// ## Dependencies
//
// - [EnsureGovernance]
func MakeSetSlashingRateCall(slashingRate0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsFlip: true,
		AsFlipField0: &types.PalletCfFlipPalletCall{
			IsSetSlashingRate:              true,
			AsSetSlashingRateSlashingRate0: slashingRate0,
		},
	}
}

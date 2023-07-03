package emissions

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Updates the emission rate to Validators.
//
// Can only be called by the root origin.
//
// ## Events
//
//   - [CurrentAuthorityInflationEmissionsUpdated](Event::
//     CurrentAuthorityInflationEmissionsUpdated)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeUpdateCurrentAuthorityEmissionInflationCall(inflation0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsEmissions: true,
		AsEmissionsField0: &types.PalletCfEmissionsPalletCall{
			IsUpdateCurrentAuthorityEmissionInflation:           true,
			AsUpdateCurrentAuthorityEmissionInflationInflation0: inflation0,
		},
	}
}

// Updates the emission rate to Backup nodes.
//
// ## Events
//
// - [BackupNodeInflationEmissionsUpdated](Event:: BackupNodeInflationEmissionsUpdated)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeUpdateBackupNodeEmissionInflationCall(inflation0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsEmissions: true,
		AsEmissionsField0: &types.PalletCfEmissionsPalletCall{
			IsUpdateBackupNodeEmissionInflation:           true,
			AsUpdateBackupNodeEmissionInflationInflation0: inflation0,
		},
	}
}

// Updates the Supply Update interval.
//
// ## Events
//
// - [SupplyUpdateIntervalUpdated](Event:: SupplyUpdateIntervalUpdated)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeUpdateSupplyUpdateIntervalCall(value0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsEmissions: true,
		AsEmissionsField0: &types.PalletCfEmissionsPalletCall{
			IsUpdateSupplyUpdateInterval:       true,
			AsUpdateSupplyUpdateIntervalValue0: value0,
		},
	}
}

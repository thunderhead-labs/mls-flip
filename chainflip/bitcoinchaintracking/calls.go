package bitcoinchaintracking

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Logs the latest known state of the external chain defined by [Config::TargetChain].
//
// ## Events
//
// - [Event::ChainStateUpdated]
//
// ## Errors
//
// - [Error::StaleDataSubmitted]
func MakeUpdateChainStateCall(state0 types.BitcoinTrackedData) types.RuntimeCall {
	return types.RuntimeCall{
		IsBitcoinChainTracking: true,
		AsBitcoinChainTrackingField0: &types.PalletCfChainTrackingPalletCall2{
			IsUpdateChainState:       true,
			AsUpdateChainStateState0: state0,
		},
	}
}

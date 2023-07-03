package polkadotchaintracking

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
func MakeUpdateChainStateCall(state0 types.PolkadotTrackedData) types.RuntimeCall {
	return types.RuntimeCall{
		IsPolkadotChainTracking: true,
		AsPolkadotChainTrackingField0: &types.PalletCfChainTrackingPalletCall1{
			IsUpdateChainState:       true,
			AsUpdateChainStateState0: state0,
		},
	}
}

package ethereumchaintracking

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
func MakeUpdateChainStateCall(state0 types.EthereumTrackedData) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumChainTracking: true,
		AsEthereumChainTrackingField0: &types.PalletCfChainTrackingPalletCall{
			IsUpdateChainState:       true,
			AsUpdateChainStateState0: state0,
		},
	}
}

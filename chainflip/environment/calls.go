package environment

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Changes the current system state.
//
// ## Events
//
// - [SystemStateUpdated](Event::SystemStateUpdated)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeSetSystemStateCall(state0 types.SystemState) types.RuntimeCall {
	return types.RuntimeCall{
		IsEnvironment: true,
		AsEnvironmentField0: &types.PalletCfEnvironmentPalletCall{
			IsSetSystemState:       true,
			AsSetSystemStateState0: &state0,
		},
	}
}

// Adds or updates an asset address in the map of supported ETH assets.
//
// ## Events
//
// - [EthereumSupportedAssetsUpdated](Event::EthereumSupportedAssetsUpdated)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeUpdateSupportedEthAssetsCall(asset0 types.Asset, address1 [20]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsEnvironment: true,
		AsEnvironmentField0: &types.PalletCfEnvironmentPalletCall{
			IsUpdateSupportedEthAssets:         true,
			AsUpdateSupportedEthAssetsAsset0:   asset0,
			AsUpdateSupportedEthAssetsAddress1: address1,
		},
	}
}

// Sets the current on-chain CFE settings
//
// ## Events
//
// - [CfeSettingsUpdated](Event::CfeSettingsUpdated)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeSetCfeSettingsCall(cfeSettings0 types.CfeSettings) types.RuntimeCall {
	return types.RuntimeCall{
		IsEnvironment: true,
		AsEnvironmentField0: &types.PalletCfEnvironmentPalletCall{
			IsSetCfeSettings:             true,
			AsSetCfeSettingsCfeSettings0: cfeSettings0,
		},
	}
}

// Initiates the Polkadot Vault Creation Apicall. This governance action needs to be called
// when the first rotation is initiated after polkadot activation. The rotation will stall
// after keygen is completed and emit the event AwaitingGovernanceAction after which this
// governance extrinsic needs to be called
//
// ## Events
//
// - [PolkadotVaultCreationCallInitiated](Event::PolkadotVaultCreationCallInitiated)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeCreatePolkadotVaultCall(dotAggkey0 [32]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsEnvironment: true,
		AsEnvironmentField0: &types.PalletCfEnvironmentPalletCall{
			IsCreatePolkadotVault:           true,
			AsCreatePolkadotVaultDotAggkey0: dotAggkey0,
		},
	}
}

// Manually initiates Polkadot vault key rotation completion steps so Epoch rotation can be
// continued and sets the Polkadot Pure Proxy Vault in environment pallet. The extrinsic
// takes in the dot_pure_proxy_vault_key, which is obtained from the Polkadot blockchain as
// a result of creating a polkadot vault which is done by executing the extrinsic
// create_polkadot_vault(), dot_witnessed_aggkey, the aggkey which initiated the polkadot
// creation transaction and the tx hash and block number of the Polkadot block the
// vault creation transaction was witnessed in. This extrinsic should complete the Polkadot
// initiation process and the vault should rotate successfully.
//
// ## Events
//
// - [PolkadotVaultCreationCallInitiated](Event::PolkadotVaultCreationCallInitiated)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeWitnessPolkadotVaultCreationCall(dotPureProxyVaultKey0 [32]byte, dotWitnessedAggkey1 [32]byte, txId2 types.TxId, broadcastId3 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsEnvironment: true,
		AsEnvironmentField0: &types.PalletCfEnvironmentPalletCall{
			IsWitnessPolkadotVaultCreation:                      true,
			AsWitnessPolkadotVaultCreationDotPureProxyVaultKey0: dotPureProxyVaultKey0,
			AsWitnessPolkadotVaultCreationDotWitnessedAggkey1:   dotWitnessedAggkey1,
			AsWitnessPolkadotVaultCreationTxId2:                 txId2,
			AsWitnessPolkadotVaultCreationBroadcastId3:          broadcastId3,
		},
	}
}

// Manually witnesses the current Bitcoin block number to complete the pending vault
// rotation.
//
// ## Events
//
// - [BitcoinBlockNumberSetForVault](Event::BitcoinBlockNumberSetForVault)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeWitnessCurrentBitcoinBlockNumberForKeyCall(blockNumber0 uint64, newPublicKey1 types.AggKey1) types.RuntimeCall {
	return types.RuntimeCall{
		IsEnvironment: true,
		AsEnvironmentField0: &types.PalletCfEnvironmentPalletCall{
			IsWitnessCurrentBitcoinBlockNumberForKey:              true,
			AsWitnessCurrentBitcoinBlockNumberForKeyBlockNumber0:  blockNumber0,
			AsWitnessCurrentBitcoinBlockNumberForKeyNewPublicKey1: newPublicKey1,
		},
	}
}

func MakeUpdatePolkadotRuntimeVersionCall(runtimeVersion0 types.RuntimeVersion) types.RuntimeCall {
	return types.RuntimeCall{
		IsEnvironment: true,
		AsEnvironmentField0: &types.PalletCfEnvironmentPalletCall{
			IsUpdatePolkadotRuntimeVersion:                true,
			AsUpdatePolkadotRuntimeVersionRuntimeVersion0: runtimeVersion0,
		},
	}
}

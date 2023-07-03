package ethereumingressegress

import (
	types1 "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	types "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Callback for when a signature is accepted by the chain.
func MakeFinaliseIngressCall(addresses0 []types.TupleOfEthereumChannelIdByteArray20) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumIngressEgress: true,
		AsEthereumIngressEgressField0: &types.PalletCfIngressEgressPalletCall{
			IsFinaliseIngress:           true,
			AsFinaliseIngressAddresses0: addresses0,
		},
	}
}

// Sets if an asset is not allowed to be sent out of the chain via Egress.
// Requires Governance
//
// ## Events
//
// - [On update](Event::AssetEgressDisabled)
func MakeDisableAssetEgressCall(asset0 types.Asset, disabled1 bool) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumIngressEgress: true,
		AsEthereumIngressEgressField0: &types.PalletCfIngressEgressPalletCall{
			IsDisableAssetEgress:          true,
			AsDisableAssetEgressAsset0:    asset0,
			AsDisableAssetEgressDisabled1: disabled1,
		},
	}
}

// Send up to `maybe_size` number of scheduled transactions out for a specific chain.
// If None is set for `maybe_size`, send all scheduled transactions.
// Requires governance
//
// ## Events
//
// - [on_success](Event::BatchBroadcastRequested)
func MakeEgressScheduledFetchTransferCall(maybeSize0 types.OptionTUint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumIngressEgress: true,
		AsEthereumIngressEgressField0: &types.PalletCfIngressEgressPalletCall{
			IsEgressScheduledFetchTransfer:           true,
			AsEgressScheduledFetchTransferMaybeSize0: &maybeSize0,
		},
	}
}

// Called when funds have been deposited into the given address.
//
// Requires `EnsureWitnessed` origin.
func MakeProcessDepositsCall(depositWitnesses0 []types.DepositWitness) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumIngressEgress: true,
		AsEthereumIngressEgressField0: &types.PalletCfIngressEgressPalletCall{
			IsProcessDeposits:                  true,
			AsProcessDepositsDepositWitnesses0: depositWitnesses0,
		},
	}
}

// Send up to `maybe_size` number of scheduled Cross chain messages out.
// If None is set for `maybe_size`, send all scheduled CCMs.
// Requires governance
//
// ## Events
//
// - [on_sucessful_ccm](Event::CcmBroadcastRequested)
// - [on_failed_ccm](Event::CcmEgressInvalid)
func MakeEgressScheduledCcmsCall(maybeSize0 types.OptionTUint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumIngressEgress: true,
		AsEthereumIngressEgressField0: &types.PalletCfIngressEgressPalletCall{
			IsEgressScheduledCcms:           true,
			AsEgressScheduledCcmsMaybeSize0: &maybeSize0,
		},
	}
}

// Send the specified CCM messages out to the target chain.
// Assets disabled from egress will not be sent.
// Requires governance
//
// ## Events
//
// - [on_sucessful_ccm](Event::CcmBroadcastRequested)
// - [on_failed_ccm](Event::CcmEgressInvalid)
func MakeEgressScheduledCcmsByEgressIdCall(egressIds0 []types.TupleOfForeignChainUint64) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumIngressEgress: true,
		AsEthereumIngressEgressField0: &types.PalletCfIngressEgressPalletCall{
			IsEgressScheduledCcmsByEgressId:           true,
			AsEgressScheduledCcmsByEgressIdEgressIds0: egressIds0,
		},
	}
}

// Sets the minimum deposit ammount allowed for an asset.
// Requires governance
//
// ## Events
//
// - [on_sucess](Event::MinimumDepositSet)
func MakeSetMinimumDepositCall(asset0 types.Asset, minimumDeposit1 types1.U128) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumIngressEgress: true,
		AsEthereumIngressEgressField0: &types.PalletCfIngressEgressPalletCall{
			IsSetMinimumDeposit:                true,
			AsSetMinimumDepositAsset0:          asset0,
			AsSetMinimumDepositMinimumDeposit1: minimumDeposit1,
		},
	}
}

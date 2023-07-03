package bitcoiningressegress

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Callback for when a signature is accepted by the chain.
func MakeFinaliseIngressCall(addresses0 []types.TupleOfUint64ByteSlice) types.RuntimeCall {
	return types.RuntimeCall{
		IsBitcoinIngressEgress: true,
		AsBitcoinIngressEgressField0: &types.PalletCfIngressEgressPalletCall2{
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
func MakeDisableAssetEgressCall(asset0 types.Asset3, disabled1 bool) types.RuntimeCall {
	return types.RuntimeCall{
		IsBitcoinIngressEgress: true,
		AsBitcoinIngressEgressField0: &types.PalletCfIngressEgressPalletCall2{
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
		IsBitcoinIngressEgress: true,
		AsBitcoinIngressEgressField0: &types.PalletCfIngressEgressPalletCall2{
			IsEgressScheduledFetchTransfer:           true,
			AsEgressScheduledFetchTransferMaybeSize0: &maybeSize0,
		},
	}
}

// Called when funds have been deposited into the given address.
//
// Requires `EnsureWitnessed` origin.
func MakeProcessDepositsCall(depositWitnesses0 []types.DepositWitness2) types.RuntimeCall {
	return types.RuntimeCall{
		IsBitcoinIngressEgress: true,
		AsBitcoinIngressEgressField0: &types.PalletCfIngressEgressPalletCall2{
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
		IsBitcoinIngressEgress: true,
		AsBitcoinIngressEgressField0: &types.PalletCfIngressEgressPalletCall2{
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
		IsBitcoinIngressEgress: true,
		AsBitcoinIngressEgressField0: &types.PalletCfIngressEgressPalletCall2{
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
func MakeSetMinimumDepositCall(asset0 types.Asset3, minimumDeposit1 uint64) types.RuntimeCall {
	return types.RuntimeCall{
		IsBitcoinIngressEgress: true,
		AsBitcoinIngressEgressField0: &types.PalletCfIngressEgressPalletCall2{
			IsSetMinimumDeposit:                true,
			AsSetMinimumDepositAsset0:          asset0,
			AsSetMinimumDepositMinimumDeposit1: minimumDeposit1,
		},
	}
}

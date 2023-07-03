package swapping

import (
	types1 "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	types "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Request a swap deposit address.
//
// ## Events
//
// - [SwapDepositAddressReady](Event::SwapDepositAddressReady)
func MakeRequestSwapDepositAddressCall(sourceAsset0 types.Asset1, destinationAsset1 types.Asset1, destinationAddress2 types.EncodedAddress, brokerCommissionBps3 uint16, messageMetadata4 types.OptionTCcmDepositMetadata) types.RuntimeCall {
	return types.RuntimeCall{
		IsSwapping: true,
		AsSwappingField0: &types.PalletCfSwappingPalletCall{
			IsRequestSwapDepositAddress:                     true,
			AsRequestSwapDepositAddressSourceAsset0:         sourceAsset0,
			AsRequestSwapDepositAddressDestinationAsset1:    destinationAsset1,
			AsRequestSwapDepositAddressDestinationAddress2:  destinationAddress2,
			AsRequestSwapDepositAddressBrokerCommissionBps3: brokerCommissionBps3,
			AsRequestSwapDepositAddressMessageMetadata4:     messageMetadata4,
		},
	}
}

// Brokers can withdraw their collected fees.
//
// ## Events
//
// - [WithdrawalRequested](Event::WithdrawalRequested)
func MakeWithdrawCall(asset0 types.Asset1, destinationAddress1 types.EncodedAddress) types.RuntimeCall {
	return types.RuntimeCall{
		IsSwapping: true,
		AsSwappingField0: &types.PalletCfSwappingPalletCall{
			IsWithdraw:                    true,
			AsWithdrawAsset0:              asset0,
			AsWithdrawDestinationAddress1: destinationAddress1,
		},
	}
}

// Allow Witnessers to submit a Swap request on the behalf of someone else.
// Requires Witnesser origin.
//
// ## Events
//
// - [SwapScheduled](Event::SwapScheduled)
// - [SwapAmountTooLow](Event::SwapAmountTooLow)
func MakeScheduleSwapFromContractCall(from0 types.Asset1, to1 types.Asset1, depositAmount2 types1.U128, destinationAddress3 types.EncodedAddress, txHash4 [32]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsSwapping: true,
		AsSwappingField0: &types.PalletCfSwappingPalletCall{
			IsScheduleSwapFromContract:                    true,
			AsScheduleSwapFromContractFrom0:               from0,
			AsScheduleSwapFromContractTo1:                 to1,
			AsScheduleSwapFromContractDepositAmount2:      depositAmount2,
			AsScheduleSwapFromContractDestinationAddress3: destinationAddress3,
			AsScheduleSwapFromContractTxHash4:             txHash4,
		},
	}
}

// Process the deposit of a CCM swap.
func MakeCcmDepositCall(sourceAsset0 types.Asset1, depositAmount1 types1.U128, destinationAsset2 types.Asset1, destinationAddress3 types.EncodedAddress, messageMetadata4 types.CcmDepositMetadata) types.RuntimeCall {
	return types.RuntimeCall{
		IsSwapping: true,
		AsSwappingField0: &types.PalletCfSwappingPalletCall{
			IsCcmDeposit:                    true,
			AsCcmDepositSourceAsset0:        sourceAsset0,
			AsCcmDepositDepositAmount1:      depositAmount1,
			AsCcmDepositDestinationAsset2:   destinationAsset2,
			AsCcmDepositDestinationAddress3: destinationAddress3,
			AsCcmDepositMessageMetadata4:    messageMetadata4,
		},
	}
}

// Register the account as a Broker.
//
// Account roles are immutable once registered.
func MakeRegisterAsBrokerCall() types.RuntimeCall {
	return types.RuntimeCall{
		IsSwapping: true,
		AsSwappingField0: &types.PalletCfSwappingPalletCall{
			IsRegisterAsBroker: true,
		},
	}
}

// Sets the lifetime of swap channels.
//
// Requires Governance.
//
// ## Events
//
// - [On update](Event::SwapTtlSet)
func MakeSetSwapTtlCall(ttl0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsSwapping: true,
		AsSwappingField0: &types.PalletCfSwappingPalletCall{
			IsSetSwapTtl:     true,
			AsSetSwapTtlTtl0: ttl0,
		},
	}
}

// Sets the Minimum swap amount allowed for an asset.
//
// Requires Governance.
//
// ## Events
//
// - [On update](Event::MinimumSwapAmountSet)
func MakeSetMinimumSwapAmountCall(asset0 types.Asset1, amount1 types1.U128) types.RuntimeCall {
	return types.RuntimeCall{
		IsSwapping: true,
		AsSwappingField0: &types.PalletCfSwappingPalletCall{
			IsSetMinimumSwapAmount:        true,
			AsSetMinimumSwapAmountAsset0:  asset0,
			AsSetMinimumSwapAmountAmount1: amount1,
		},
	}
}

// Sets the Minimum gas budget for CCMs.
//
// Requires Governance.
//
// ## Events
//
// - [On update](Event::MinimumCcmGasBudgetSet)
func MakeSetMinimumCcmGasBudgetCall(asset0 types.Asset1, amount1 types1.U128) types.RuntimeCall {
	return types.RuntimeCall{
		IsSwapping: true,
		AsSwappingField0: &types.PalletCfSwappingPalletCall{
			IsSetMinimumCcmGasBudget:        true,
			AsSetMinimumCcmGasBudgetAsset0:  asset0,
			AsSetMinimumCcmGasBudgetAmount1: amount1,
		},
	}
}

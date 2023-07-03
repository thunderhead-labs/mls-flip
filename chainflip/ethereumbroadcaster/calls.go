package ethereumbroadcaster

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Submitted by the nominated node when they cannot sign the transaction.
// This triggers a retry of the signing of the transaction
//
// ## Events
//
// - N/A
//
// ## Errors
//
// - [InvalidBroadcastAttemptId](Error::InvalidBroadcastAttemptId)
// - [InvalidSigner](Error::InvalidSigner)
func MakeTransactionSigningFailureCall(broadcastAttemptId0 types.BroadcastAttemptId) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumBroadcaster: true,
		AsEthereumBroadcasterField0: &types.PalletCfBroadcastPalletCall{
			IsTransactionSigningFailure:                    true,
			AsTransactionSigningFailureBroadcastAttemptId0: broadcastAttemptId0,
		},
	}
}

// A callback to be used when a threshold signature request completes. Retrieves the
// requested signature, uses the configured [TransactionBuilder] to build the transaction
// and then initiates the broadcast sequence.
//
// ## Events
//
// - See [Call::start_broadcast].
//
// ## Errors
//
// - [Error::ThresholdSignatureUnavailable]
func MakeOnSignatureReadyCall(thresholdRequestId0 uint32, thresholdSignaturePayload1 [32]byte, apiCall2 types.EthereumApi, broadcastId3 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumBroadcaster: true,
		AsEthereumBroadcasterField0: &types.PalletCfBroadcastPalletCall{
			IsOnSignatureReady:                           true,
			AsOnSignatureReadyThresholdRequestId0:        thresholdRequestId0,
			AsOnSignatureReadyThresholdSignaturePayload1: thresholdSignaturePayload1,
			AsOnSignatureReadyApiCall2:                   &apiCall2,
			AsOnSignatureReadyBroadcastId3:               broadcastId3,
		},
	}
}

// Nodes have witnessed that a signature was accepted on the target chain.
//
// We add to the deficit to later be refunded, and clean up storage related to
// this broadcast, reporting any nodes who failed this particular broadcast before
// this success.
//
// ## Events
//
// - [BroadcastSuccess](Event::BroadcastSuccess)
//
// ## Errors
//
// - [InvalidPayload](Event::InvalidPayload)
// - [InvalidBroadcastAttemptId](Event::InvalidBroadcastAttemptId)
func MakeTransactionSucceededCall(blockNumber0 uint64, txOutId1 types.SchnorrVerificationComponents, signerId2 [20]byte, txFee3 types.TransactionFee) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumBroadcaster: true,
		AsEthereumBroadcasterField0: &types.PalletCfBroadcastPalletCall{
			IsTransactionSucceeded:             true,
			AsTransactionSucceededBlockNumber0: blockNumber0,
			AsTransactionSucceededTxOutId1:     txOutId1,
			AsTransactionSucceededSignerId2:    signerId2,
			AsTransactionSucceededTxFee3:       txFee3,
		},
	}
}

func MakeStressTestCall(howMany0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumBroadcaster: true,
		AsEthereumBroadcasterField0: &types.PalletCfBroadcastPalletCall{
			IsStressTest:         true,
			AsStressTestHowMany0: howMany0,
		},
	}
}

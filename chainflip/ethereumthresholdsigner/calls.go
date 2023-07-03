package ethereumthresholdsigner

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// A threshold signature ceremony has succeeded.
//
// This is an **Unsigned** Extrinsic, meaning validation is performed in the
// [ValidateUnsigned] implementation for this pallet. This means that this call can only be
// triggered if the associated signature is valid, and therfore we don't need to check it
// again inside the call.
//
// ## Events
//
// - [ThresholdSignatureSuccess](Event::ThresholdSignatureSuccess)
// - [ThresholdDispatchComplete](Event::ThresholdDispatchComplete)
//
// ## Errors
//
// - [InvalidCeremonyId](sp_runtime::traits::InvalidCeremonyId)
// - [BadOrigin](sp_runtime::traits::BadOrigin)
func MakeSignatureSuccessCall(ceremonyId0 uint64, signature1 types.SchnorrVerificationComponents) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumThresholdSigner: true,
		AsEthereumThresholdSignerField0: &types.PalletCfThresholdSignaturePalletCall{
			IsSignatureSuccess:            true,
			AsSignatureSuccessCeremonyId0: ceremonyId0,
			AsSignatureSuccessSignature1:  signature1,
		},
	}
}

// Report that a threshold signature ceremony has failed and incriminate the guilty
// participants.
//
// The `offenders` argument takes a [BTreeSet]
//
// ## Events
//
// - [FailureReportProcessed](Event::FailureReportProcessed)
//
// ## Errors
//
// - [InvalidCeremonyId](Error::InvalidCeremonyId)
// - [InvalidRespondent](Error::InvalidRespondent)
func MakeReportSignatureFailedCall(id0 uint64, offenders1 [][32]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumThresholdSigner: true,
		AsEthereumThresholdSignerField0: &types.PalletCfThresholdSignaturePalletCall{
			IsReportSignatureFailed:           true,
			AsReportSignatureFailedId0:        id0,
			AsReportSignatureFailedOffenders1: offenders1,
		},
	}
}

func MakeSetThresholdSignatureTimeoutCall(newTimeout0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumThresholdSigner: true,
		AsEthereumThresholdSignerField0: &types.PalletCfThresholdSignaturePalletCall{
			IsSetThresholdSignatureTimeout:            true,
			AsSetThresholdSignatureTimeoutNewTimeout0: newTimeout0,
		},
	}
}

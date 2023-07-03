package ethereumvault

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Report the outcome of a keygen ceremony.
//
// See [`KeygenOutcome`] for possible outcomes.
//
// ## Events
//
// - [KeygenSuccessReported](Event::KeygenSuccessReported)
// - [KeygenFailureReported](Event::KeygenFailureReported)
//
// ## Errors
//
// - [NoActiveRotation](Error::NoActiveRotation)
// - [InvalidRotationStatus](Error::InvalidRotationStatus)
// - [InvalidCeremonyId](Error::InvalidCeremonyId)
//
// ## Dependencies
//
// - [Threshold Signer Trait](ThresholdSigner)
func MakeReportKeygenOutcomeCall(ceremonyId0 uint64, reportedOutcome1 types.ResultTAggKey) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumVault: true,
		AsEthereumVaultField0: &types.PalletCfVaultsPalletCall{
			IsReportKeygenOutcome:                 true,
			AsReportKeygenOutcomeCeremonyId0:      ceremonyId0,
			AsReportKeygenOutcomeReportedOutcome1: reportedOutcome1,
		},
	}
}

func MakeReportKeyHandoverOutcomeCall(ceremonyId0 uint64, reportedOutcome1 types.ResultTAggKey) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumVault: true,
		AsEthereumVaultField0: &types.PalletCfVaultsPalletCall{
			IsReportKeyHandoverOutcome:                 true,
			AsReportKeyHandoverOutcomeCeremonyId0:      ceremonyId0,
			AsReportKeyHandoverOutcomeReportedOutcome1: reportedOutcome1,
		},
	}
}

// A callback to be used when the threshold signing ceremony used for keygen verification
// completes.
//
// ## Events
//
// - [KeygenVerificationSuccess](Event::KeygenVerificationSuccess)
// - [KeygenFailure](Event::KeygenFailure)
//
// ## Errors
//
// - [ThresholdSignatureUnavailable](Error::ThresholdSignatureUnavailable)
func MakeOnKeygenVerificationResultCall(keygenCeremonyId0 uint64, thresholdRequestId1 uint32, newPublicKey2 types.AggKey) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumVault: true,
		AsEthereumVaultField0: &types.PalletCfVaultsPalletCall{
			IsOnKeygenVerificationResult:                    true,
			AsOnKeygenVerificationResultKeygenCeremonyId0:   keygenCeremonyId0,
			AsOnKeygenVerificationResultThresholdRequestId1: thresholdRequestId1,
			AsOnKeygenVerificationResultNewPublicKey2:       newPublicKey2,
		},
	}
}

// A vault rotation event has been witnessed, we update the vault with the new key.
//
// ## Events
//
// - [VaultRotationCompleted](Event::VaultRotationCompleted)
//
// ## Errors
//
// - [NoActiveRotation](Error::NoActiveRotation)
// - [InvalidRotationStatus](Error::InvalidRotationStatus)
//
// ## Dependencies
//
// - [Epoch Info Trait](EpochInfo)
func MakeVaultKeyRotatedCall(blockNumber0 uint64, txId1 [32]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumVault: true,
		AsEthereumVaultField0: &types.PalletCfVaultsPalletCall{
			IsVaultKeyRotated:             true,
			AsVaultKeyRotatedBlockNumber0: blockNumber0,
			AsVaultKeyRotatedTxId1:        txId1,
		},
	}
}

func MakeVaultKeyRotatedOutCall(blockNumber0 uint64, txOutId1 types.SchnorrVerificationComponents) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumVault: true,
		AsEthereumVaultField0: &types.PalletCfVaultsPalletCall{
			IsVaultKeyRotatedOut:             true,
			AsVaultKeyRotatedOutBlockNumber0: blockNumber0,
			AsVaultKeyRotatedOutTxOutId1:     txOutId1,
		},
	}
}

// The vault's key has been updated externally, outside of the rotation
// cycle. This is an unexpected event as far as our chain is concerned, and
// the only thing we can do is to halt and wait for further governance
// intervention.
//
// ## Events
//
// - [VaultRotatedExternally](Event::VaultRotatedExternally)
// - [SystemStateHasBeenChanged](Event::SystemStateHasBeenChanged)
//
// ## Errors
//
// - None
//
// ## Dependencies
//
// - [Epoch Info Trait](EpochInfo)
func MakeVaultKeyRotatedExternallyCall(newPublicKey0 types.AggKey, blockNumber1 uint64, txId2 [32]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumVault: true,
		AsEthereumVaultField0: &types.PalletCfVaultsPalletCall{
			IsVaultKeyRotatedExternally:              true,
			AsVaultKeyRotatedExternallyNewPublicKey0: newPublicKey0,
			AsVaultKeyRotatedExternallyBlockNumber1:  blockNumber1,
			AsVaultKeyRotatedExternallyTxId2:         txId2,
		},
	}
}

func MakeSetKeygenResponseTimeoutCall(newTimeout0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumVault: true,
		AsEthereumVaultField0: &types.PalletCfVaultsPalletCall{
			IsSetKeygenResponseTimeout:            true,
			AsSetKeygenResponseTimeoutNewTimeout0: newTimeout0,
		},
	}
}

func MakeSetKeygenSlashRateCall(percentOfTotalFunds0 byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsEthereumVault: true,
		AsEthereumVaultField0: &types.PalletCfVaultsPalletCall{
			IsSetKeygenSlashRate:                     true,
			AsSetKeygenSlashRatePercentOfTotalFunds0: percentOfTotalFunds0,
		},
	}
}

package polkadotvault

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
func MakeReportKeygenOutcomeCall(ceremonyId0 uint64, reportedOutcome1 types.ResultTByteArray32) types.RuntimeCall {
	return types.RuntimeCall{
		IsPolkadotVault: true,
		AsPolkadotVaultField0: &types.PalletCfVaultsPalletCall1{
			IsReportKeygenOutcome:                 true,
			AsReportKeygenOutcomeCeremonyId0:      ceremonyId0,
			AsReportKeygenOutcomeReportedOutcome1: reportedOutcome1,
		},
	}
}

func MakeReportKeyHandoverOutcomeCall(ceremonyId0 uint64, reportedOutcome1 types.ResultTByteArray32) types.RuntimeCall {
	return types.RuntimeCall{
		IsPolkadotVault: true,
		AsPolkadotVaultField0: &types.PalletCfVaultsPalletCall1{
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
func MakeOnKeygenVerificationResultCall(keygenCeremonyId0 uint64, thresholdRequestId1 uint32, newPublicKey2 [32]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsPolkadotVault: true,
		AsPolkadotVaultField0: &types.PalletCfVaultsPalletCall1{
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
func MakeVaultKeyRotatedCall(blockNumber0 uint32, txId1 types.TxId) types.RuntimeCall {
	return types.RuntimeCall{
		IsPolkadotVault: true,
		AsPolkadotVaultField0: &types.PalletCfVaultsPalletCall1{
			IsVaultKeyRotated:             true,
			AsVaultKeyRotatedBlockNumber0: blockNumber0,
			AsVaultKeyRotatedTxId1:        txId1,
		},
	}
}

func MakeVaultKeyRotatedOutCall(blockNumber0 uint32, txOutId1 [64]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsPolkadotVault: true,
		AsPolkadotVaultField0: &types.PalletCfVaultsPalletCall1{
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
func MakeVaultKeyRotatedExternallyCall(newPublicKey0 [32]byte, blockNumber1 uint32, txId2 types.TxId) types.RuntimeCall {
	return types.RuntimeCall{
		IsPolkadotVault: true,
		AsPolkadotVaultField0: &types.PalletCfVaultsPalletCall1{
			IsVaultKeyRotatedExternally:              true,
			AsVaultKeyRotatedExternallyNewPublicKey0: newPublicKey0,
			AsVaultKeyRotatedExternallyBlockNumber1:  blockNumber1,
			AsVaultKeyRotatedExternallyTxId2:         txId2,
		},
	}
}

func MakeSetKeygenResponseTimeoutCall(newTimeout0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsPolkadotVault: true,
		AsPolkadotVaultField0: &types.PalletCfVaultsPalletCall1{
			IsSetKeygenResponseTimeout:            true,
			AsSetKeygenResponseTimeoutNewTimeout0: newTimeout0,
		},
	}
}

func MakeSetKeygenSlashRateCall(percentOfTotalFunds0 byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsPolkadotVault: true,
		AsPolkadotVaultField0: &types.PalletCfVaultsPalletCall1{
			IsSetKeygenSlashRate:                     true,
			AsSetKeygenSlashRatePercentOfTotalFunds0: percentOfTotalFunds0,
		},
	}
}

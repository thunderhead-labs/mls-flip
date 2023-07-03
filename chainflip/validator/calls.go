package validator

import (
	types1 "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	types "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Update the percentage of the epoch period that redemptions are permitted
//
// # The dispatch origin of this function must be governance
//
// ## Events
//
// - [RedemptionPeriodUpdated](Event::RedemptionPeriodUpdated)
//
// ## Errors
//
// - [InvalidRedemptionPeriod](Error::InvalidRedemptionPeriod)
//
// ## Dependencies
//
// - [EnsureGovernance]
func MakeUpdatePeriodForRedemptionsCall(percentage0 byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsValidator: true,
		AsValidatorField0: &types.PalletCfValidatorPalletCall{
			IsUpdatePeriodForRedemptions:            true,
			AsUpdatePeriodForRedemptionsPercentage0: percentage0,
		},
	}
}

// Sets the number of blocks an epoch should run for
//
// The dispatch origin of this function must be root.
//
// ## Events
//
// - [EpochDurationChanged](Event::EpochDurationChanged)
//
// ## Errors
//
// - [RotationInProgress](Error::RotationInProgress)
// - [InvalidEpoch](Error::InvalidEpoch)
//
// ## Dependencies
//
// - [EnsureGovernance]
func MakeSetBlocksForEpochCall(numberOfBlocks0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsValidator: true,
		AsValidatorField0: &types.PalletCfValidatorPalletCall{
			IsSetBlocksForEpoch:                true,
			AsSetBlocksForEpochNumberOfBlocks0: numberOfBlocks0,
		},
	}
}

// Force a new epoch. From the next block we will try to move to a new
// epoch and rotate our validators.
//
// The dispatch origin of this function must be root.
//
// ## Events
//
// - [ForceRotationRequested](Event::ForceRotationRequested)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
// - [RotationInProgress](Error::RotationInProgress)
//
// ## Weight
//
// The weight is related to the number of bidders. Getting that number is quite expensive
// so we use 2 * authority_count as an approximation.
func MakeForceRotationCall() types.RuntimeCall {
	return types.RuntimeCall{
		IsValidator: true,
		AsValidatorField0: &types.PalletCfValidatorPalletCall{
			IsForceRotation: true,
		},
	}
}

// Allow a node to set their keys for upcoming sessions
//
// The dispatch origin of this function must be signed.
//
// ## Events
//
// - None
//
// ## Errors
//
// - None
//
// ## Dependencies
//
// - [Session Pallet](pallet_session::Config)
func MakeSetKeysCall(keys0 types.SessionKeys, proof1 []byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsValidator: true,
		AsValidatorField0: &types.PalletCfValidatorPalletCall{
			IsSetKeys:       true,
			AsSetKeysKeys0:  keys0,
			AsSetKeysProof1: proof1,
		},
	}
}

// Allow a node to link their validator id to a peer id
//
// The dispatch origin of this function must be signed.
//
// ## Events
//
// - [PeerIdRegistered](Event::PeerIdRegistered)
//
// ## Errors
//
// - [BadOrigin](frame_system::error::BadOrigin)
// - [InvalidAccountPeerMappingSignature](Error::InvalidAccountPeerMappingSignature)
// - [AccountPeerMappingOverlap](Error::AccountPeerMappingOverlap)
//
// ## Dependencies
//
// - None
func MakeRegisterPeerIdCall(peerId0 [32]byte, port1 uint16, ipAddress2 types1.U128, signature3 [64]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsValidator: true,
		AsValidatorField0: &types.PalletCfValidatorPalletCall{
			IsRegisterPeerId:           true,
			AsRegisterPeerIdPeerId0:    peerId0,
			AsRegisterPeerIdPort1:      port1,
			AsRegisterPeerIdIpAddress2: ipAddress2,
			AsRegisterPeerIdSignature3: signature3,
		},
	}
}

// Allow a node to send their current cfe version.  We validate that the version is a
// not the same version stored and if not we store and emit `CFEVersionUpdated`.
//
// The dispatch origin of this function must be signed.
//
// ## Events
//
// - [CFEVersionUpdated](Event::CFEVersionUpdated)
//
// ## Errors
//
// - [BadOrigin](frame_system::error::BadOrigin)
//
// ## Dependencies
//
// - None
func MakeCfeVersionCall(newVersion0 types.SemVer) types.RuntimeCall {
	return types.RuntimeCall{
		IsValidator: true,
		AsValidatorField0: &types.PalletCfValidatorPalletCall{
			IsCfeVersion:            true,
			AsCfeVersionNewVersion0: newVersion0,
		},
	}
}

// Allow a node to set a "Vanity Name" for themselves. This is functionally
// useless but can be used to make the network a bit more friendly for
// observers. Names are required to be <= MAX_LENGTH_FOR_VANITY_NAME (64)
// UTF-8 bytes.
//
// The dispatch origin of this function must be signed.
//
// ## Events
//
// - [VanityNameSet](Event::VanityNameSet)
//
// ## Errors
//
// - [BadOrigin](frame_system::error::BadOrigin)
// - [NameTooLong](Error::NameTooLong)
// - [InvalidCharactersInName](Error::InvalidCharactersInName)
//
// ## Dependencies
//
// - None
func MakeSetVanityNameCall(name0 []byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsValidator: true,
		AsValidatorField0: &types.PalletCfValidatorPalletCall{
			IsSetVanityName:      true,
			AsSetVanityNameName0: name0,
		},
	}
}

// Allow governance to set the percentage of Validators that should be set
// as backup Validators. This percentage is relative to the total permitted
// number of Authorities.
//
// The dispatch origin of this function must be governance.
//
// ## Events
//
// - [BackupRewardNodePercentageUpdated](Event::BackupRewardNodePercentageUpdated)
//
// ## Errors
//
// - [BadOrigin](frame_system::error::BadOrigin)
//
// ## Dependencies
//
// - [EnsureGovernance]
func MakeSetBackupRewardNodePercentageCall(percentage0 byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsValidator: true,
		AsValidatorField0: &types.PalletCfValidatorPalletCall{
			IsSetBackupRewardNodePercentage:            true,
			AsSetBackupRewardNodePercentagePercentage0: percentage0,
		},
	}
}

// Allow governance to set the minimum size of the authority set.
//
// The dispatch origin of this function must be governance.
//
// ## Events
//
// - [BackupRewardNodePercentageUpdated](Event::BackupRewardNodePercentageUpdated)
//
// ## Errors
//
// - [BadOrigin](frame_system::error::BadOrigin)
// - [InvalidAuthoritySetSize](Error::InvalidAuthoritySetSize)
//
// ## Dependencies
//
// - [EnsureGovernance]
func MakeSetAuthoritySetMinSizeCall(minSize0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsValidator: true,
		AsValidatorField0: &types.PalletCfValidatorPalletCall{
			IsSetAuthoritySetMinSize:         true,
			AsSetAuthoritySetMinSizeMinSize0: minSize0,
		},
	}
}

// Sets the auction parameters.
//
// The dispatch origin of this function must be Governance.
//
// ## Events
//
// - [AuctionParametersChanged](Event::AuctionParametersChanged)
//
// ## Errors
//
// - [InvalidAuctionParameters](Error::InvalidAuctionParameters)
func MakeSetAuctionParametersCall(parameters0 types.SetSizeParameters) types.RuntimeCall {
	return types.RuntimeCall{
		IsValidator: true,
		AsValidatorField0: &types.PalletCfValidatorPalletCall{
			IsSetAuctionParameters:            true,
			AsSetAuctionParametersParameters0: parameters0,
		},
	}
}

func MakeRegisterAsValidatorCall() types.RuntimeCall {
	return types.RuntimeCall{
		IsValidator: true,
		AsValidatorField0: &types.PalletCfValidatorPalletCall{
			IsRegisterAsValidator: true,
		},
	}
}

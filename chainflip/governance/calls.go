package governance

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Propose a governance ensured extrinsic
//
// ## Events
//
// - [Proposed](Event::Proposed)
//
// ## Errors
//
// - [NotMember](Error::NotMember)
func MakeProposeGovernanceExtrinsicCall(call0 types.RuntimeCall) types.RuntimeCall {
	return types.RuntimeCall{
		IsGovernance: true,
		AsGovernanceField0: &types.PalletCfGovernancePalletCall{
			IsProposeGovernanceExtrinsic:      true,
			AsProposeGovernanceExtrinsicCall0: &call0,
		},
	}
}

// Sets a new set of governance members
// **Can only be called via the Governance Origin**
//
// Sets a new set of governance members. Note that this can be called with an empty vector
// to remove the possibility to govern the chain at all.
//
// ## Events
//
// - None
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeNewMembershipSetCall(accounts0 [][32]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsGovernance: true,
		AsGovernanceField0: &types.PalletCfGovernancePalletCall{
			IsNewMembershipSet:          true,
			AsNewMembershipSetAccounts0: accounts0,
		},
	}
}

// Performs a runtime upgrade of the Chainflip runtime
// **Can only be called via the Governance Origin**
//
// ## Events
//
// - None
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
// - [UpgradeConditionsNotMet](Error::UpgradeConditionsNotMet)
func MakeChainflipRuntimeUpgradeCall(code0 []byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsGovernance: true,
		AsGovernanceField0: &types.PalletCfGovernancePalletCall{
			IsChainflipRuntimeUpgrade:      true,
			AsChainflipRuntimeUpgradeCode0: code0,
		},
	}
}

// Approve a proposal by a given proposal id
// Approve a Proposal.
//
// ## Events
//
// - [Approved](Event::Approved)
//
// ## Errors
//
// - [NotMember](Error::NotMember)
// - [ProposalNotFound](Error::ProposalNotFound)
// - [AlreadyApproved](Error::AlreadyApproved)
func MakeApproveCall(approvedId0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsGovernance: true,
		AsGovernanceField0: &types.PalletCfGovernancePalletCall{
			IsApprove:            true,
			AsApproveApprovedId0: approvedId0,
		},
	}
}

// **Can only be called via the Governance Origin**
//
// # Execute an extrinsic as root
//
// ## Events
//
// - None
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeCallAsSudoCall(call0 types.RuntimeCall) types.RuntimeCall {
	return types.RuntimeCall{
		IsGovernance: true,
		AsGovernanceField0: &types.PalletCfGovernancePalletCall{
			IsCallAsSudo:      true,
			AsCallAsSudoCall0: &call0,
		},
	}
}

// **Can only be called via the Witnesser Origin**
//
// Set a whitelisted call hash, to be executed when someone submits a call
// via `submit_govkey_call` that matches the hash whitelisted here.
//
// ## Events
//
// - [GovKeyCallHashWhitelisted](Event::GovKeyCallHashWhitelisted)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeSetWhitelistedCallHashCall(callHash0 [32]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsGovernance: true,
		AsGovernanceField0: &types.PalletCfGovernancePalletCall{
			IsSetWhitelistedCallHash:          true,
			AsSetWhitelistedCallHashCallHash0: callHash0,
		},
	}
}

// **Can only be called via the Governance Origin or a Funded Party**
//
// Submit a call to be executed if the gov key has already committed to it.
//
// ## Events
//
// - GovKeyCallDispatched
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
// - [CallHashNotWhitelisted](Error::CallHashNotWhitelisted)
func MakeSubmitGovkeyCallCall(call0 types.RuntimeCall) types.RuntimeCall {
	return types.RuntimeCall{
		IsGovernance: true,
		AsGovernanceField0: &types.PalletCfGovernancePalletCall{
			IsSubmitGovkeyCall:      true,
			AsSubmitGovkeyCallCall0: &call0,
		},
	}
}

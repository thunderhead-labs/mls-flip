package tokenholdergovernance

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Submit a proposal. The caller will be charged a proposal fee equal to
// [Config::ProposalFee].
//
// ## Events
//
// - [ProposalSubmitted](Event::ProposalSubmitted)
//
// ## Errors
//
// - [BadOrigin](frame_system::BadOrigin)
// - [InsufficientLiquidity](pallet_cf_flip::Error::InsufficientLiquidity)
func MakeSubmitProposalCall(proposal0 types.Proposal) types.RuntimeCall {
	return types.RuntimeCall{
		IsTokenholderGovernance: true,
		AsTokenholderGovernanceField0: &types.PalletCfTokenholderGovernancePalletCall{
			IsSubmitProposal:          true,
			AsSubmitProposalProposal0: &proposal0,
		},
	}
}

// Backs a proposal. The caller signals their support for a proposal.
//
// ## Errors
//
// - [BadOrigin](frame_system::BadOrigin)
// - [ProposalDoesntExist](Error::ProposalDoesntExist)
// - [AlreadyBacked](Error::AlreadyBacked)
func MakeBackProposalCall(proposal0 types.Proposal) types.RuntimeCall {
	return types.RuntimeCall{
		IsTokenholderGovernance: true,
		AsTokenholderGovernanceField0: &types.PalletCfTokenholderGovernancePalletCall{
			IsBackProposal:          true,
			AsBackProposalProposal0: &proposal0,
		},
	}
}

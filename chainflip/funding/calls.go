package funding

import (
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// **This call can only be dispatched from the configured witness origin.**
//
// Funds have been added to an account via the StateChainGateway Smart Contract.
//
// If the account doesn't exist, we create it.
//
// ## Events
//
// - [FailedFundingAttempt](Event::FailedFundingAttempt)
// - [Funded](Event::Funded)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeFundedCall(accountId0 [32]byte, amount1 types.U128, withdrawalAddress2 [20]byte, txHash3 [32]byte) types1.RuntimeCall {
	return types1.RuntimeCall{
		IsFunding: true,
		AsFundingField0: &types1.PalletCfFundingPalletCall{
			IsFunded:                   true,
			AsFundedAccountId0:         accountId0,
			AsFundedAmount1:            amount1,
			AsFundedWithdrawalAddress2: withdrawalAddress2,
			AsFundedTxHash3:            txHash3,
		},
	}
}

// Get FLIP that is held for me by the system, signed by my authority key.
//
// On success, the implementation of [ThresholdSigner] should emit an event. The attached
// redemption request needs to be signed by a threshold of authorities in order to produce
// valid data that can be submitted to the StateChainGateway Smart Contract.
//
// An account can only have one pending redemption at a time, the funds wrapped up in the
// pending redemption are inaccessible and are not counted towards a Validator's Auction
// Bid.
//
// ## Events
//
// - None
//
// ## Errors
//
// - [PendingRedemption](Error::PendingRedemption)
// - [AuctionPhase](Error::AuctionPhase)
// - [WithdrawalAddressRestricted](Error::WithdrawalAddressRestricted)
func MakeRedeemCall(amount0 types1.RedemptionAmount, address1 [20]byte) types1.RuntimeCall {
	return types1.RuntimeCall{
		IsFunding: true,
		AsFundingField0: &types1.PalletCfFundingPalletCall{
			IsRedeem:         true,
			AsRedeemAmount0:  amount0,
			AsRedeemAddress1: address1,
		},
	}
}

// **This call can only be dispatched from the configured witness origin.**
//
// A redemption request has been finalised.
//
// Note that calling this doesn't initiate any protocol changes - the `redemption` has
// already been authorised by authority multisig. This merely signals that the
// redeemer has in fact executed the redemption via the StateChainGateway Smart
// Contract and has received their funds. This allows us to finalise any on-chain cleanup.
//
// ## Events
//
// - [RedemptionSettled](Event::RedemptionSettled)
//
// ## Errors
//
// - [NoPendingRedemption](Error::NoPendingRedemption)
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeRedeemedCall(accountId0 [32]byte, redeemedAmount1 types.U128, txHash2 [32]byte) types1.RuntimeCall {
	return types1.RuntimeCall{
		IsFunding: true,
		AsFundingField0: &types1.PalletCfFundingPalletCall{
			IsRedeemed:                true,
			AsRedeemedAccountId0:      accountId0,
			AsRedeemedRedeemedAmount1: redeemedAmount1,
			AsRedeemedTxHash2:         txHash2,
		},
	}
}

func MakeRedemptionExpiredCall(accountId0 [32]byte, blockNumber1 uint64) types1.RuntimeCall {
	return types1.RuntimeCall{
		IsFunding: true,
		AsFundingField0: &types1.PalletCfFundingPalletCall{
			IsRedemptionExpired:             true,
			AsRedemptionExpiredAccountId0:   accountId0,
			AsRedemptionExpiredBlockNumber1: blockNumber1,
		},
	}
}

// Signals a node's intent to withdraw their funds after the next auction and desist
// from future auctions. Should only be called by accounts that are not already not
// bidding.
//
// ## Events
//
// - [ActiveBidder](Event::ActiveBidder)
//
// ## Errors
//
// - [AlreadyNotBidding](Error::AlreadyNotBidding)
func MakeStopBiddingCall() types1.RuntimeCall {
	return types1.RuntimeCall{
		IsFunding: true,
		AsFundingField0: &types1.PalletCfFundingPalletCall{
			IsStopBidding: true,
		},
	}
}

// Signals a non-bidding node's intent to start bidding, and participate in the
// next auction. Should only be called if the account is in a non-bidding state.
//
// ## Events
//
// - [StartedBidding](Event::StartedBidding)
//
// ## Errors
//
// - [AlreadyBidding](Error::AlreadyBidding)
func MakeStartBiddingCall() types1.RuntimeCall {
	return types1.RuntimeCall{
		IsFunding: true,
		AsFundingField0: &types1.PalletCfFundingPalletCall{
			IsStartBidding: true,
		},
	}
}

// Updates the minimum funding required for an account, the extrinsic is gated with
// governance.
//
// ## Events
//
// - [MinimumFundingUpdated](Event::MinimumFundingUpdated)
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeUpdateMinimumFundingCall(minimumFunding0 types.U128) types1.RuntimeCall {
	return types1.RuntimeCall{
		IsFunding: true,
		AsFundingField0: &types1.PalletCfFundingPalletCall{
			IsUpdateMinimumFunding:                true,
			AsUpdateMinimumFundingMinimumFunding0: minimumFunding0,
		},
	}
}

// Updates the Withdrawal Tax, which is the amount levied on each withdrawal request.
//
// # Requires Governance
//
// ## Events
//
// - [On update](Event::RedemptionTaxAmountUpdated)
func MakeUpdateRedemptionTaxCall(amount0 types.U128) types1.RuntimeCall {
	return types1.RuntimeCall{
		IsFunding: true,
		AsFundingField0: &types1.PalletCfFundingPalletCall{
			IsUpdateRedemptionTax:        true,
			AsUpdateRedemptionTaxAmount0: amount0,
		},
	}
}

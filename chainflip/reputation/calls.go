package reputation

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// The accrual ratio can be updated and would come into play in the current heartbeat
// interval. This is gated with governance.
//
// ## Events
//
// - [AccrualRateUpdated](Event::AccrualRateUpdated)
//
// ## Errors
//
// - [InvalidAccrualReputationPoints](Error::InvalidAccrualReputationPoints)
func MakeUpdateAccrualRatioCall(reputationPoints0 int32, onlineCredits1 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsReputation: true,
		AsReputationField0: &types.PalletCfReputationPalletCall{
			IsUpdateAccrualRatio:                  true,
			AsUpdateAccrualRatioReputationPoints0: reputationPoints0,
			AsUpdateAccrualRatioOnlineCredits1:    onlineCredits1,
		},
	}
}

// Updates the penalty for missing a heartbeat.
//
// ## Events
//
// - [MissedHeartbeatPenaltyUpdated](Event::MissedHeartbeatPenaltyUpdated)
func MakeUpdateMissedHeartbeatPenaltyCall(newReputationPenalty0 int32) types.RuntimeCall {
	return types.RuntimeCall{
		IsReputation: true,
		AsReputationField0: &types.PalletCfReputationPalletCall{
			IsUpdateMissedHeartbeatPenalty:                      true,
			AsUpdateMissedHeartbeatPenaltyNewReputationPenalty0: newReputationPenalty0,
		},
	}
}

// Set the [Penalty] for an [Offence].
func MakeSetPenaltyCall(offence0 types.Offence, newPenalty1 types.Penalty) types.RuntimeCall {
	return types.RuntimeCall{
		IsReputation: true,
		AsReputationField0: &types.PalletCfReputationPalletCall{
			IsSetPenalty:            true,
			AsSetPenaltyOffence0:    offence0,
			AsSetPenaltyNewPenalty1: newPenalty1,
		},
	}
}

// A heartbeat is used to measure the liveness of a node. It is measured in blocks.
// For every interval we expect at least one heartbeat from all nodes of the network.
// Failing this they would be considered offline. Suspended validators can continue to
// submit heartbeats so that when their suspension has expired they would be considered
// online again.
//
// ## Events
//
// - None
//
// ## Errors
//
// - [BadOrigin](frame_support::error::BadOrigin)
func MakeHeartbeatCall() types.RuntimeCall {
	return types.RuntimeCall{
		IsReputation: true,
		AsReputationField0: &types.PalletCfReputationPalletCall{
			IsHeartbeat: true,
		},
	}
}

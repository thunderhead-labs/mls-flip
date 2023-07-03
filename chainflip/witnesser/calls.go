package witnesser

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Called as a witness of some external event.
//
// Think of this a vote for some action (represented by a runtime `call`) to be taken. At a
// high level:
//
// 1. Ensure we are not submitting a witness for an expired epoch
// 2. Look up the account id in the list of authorities.
// 3. Get the list of votes for the epoch and call, or an empty list if this is the first
// vote.
// 4. Add the account's vote to the list.
// 5. Check the number of votes against the required threshold.
// 6. The provided `call` will be dispatched when the configured threshold number of
// authorities have submitted an identical transaction. This can be thought of as a vote
// for the encoded [Call](Config::Call) value.
//
// This implementation uses a bitmask whereby each index to the bitmask represents an
// authority account ID in the current Epoch.
//
// **Note:**
// This implementation currently allows voting to continue even after the vote threshold is
// reached.
//
// ## Events
//
// - [WitnessExecutionFailed](Event::WitnessExecutionFailed)
//
// ## Errors
//
// - [UnauthorisedWitness](Error::UnauthorisedWitness)
// - [AuthorityIndexOutOfBounds](Error::AuthorityIndexOutOfBounds)
// - [DuplicateWitness](Error::DuplicateWitness)
func MakeWitnessAtEpochCall(call0 types.RuntimeCall, epochIndex1 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsWitnesser: true,
		AsWitnesserField0: &types.PalletCfWitnesserPalletCall{
			IsWitnessAtEpoch:            true,
			AsWitnessAtEpochCall0:       &call0,
			AsWitnessAtEpochEpochIndex1: epochIndex1,
		},
	}
}

// This allows the root user to force through a witness call.
//
// This can be useful when votes haven't reached the threshold because of witnesser
// checkpointing issues or similar.
//
// Note this does not protect against replays, so should be used with care.
func MakeForceWitnessCall(call0 types.RuntimeCall, epochIndex1 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsWitnesser: true,
		AsWitnesserField0: &types.PalletCfWitnesserPalletCall{
			IsForceWitness:            true,
			AsForceWitnessCall0:       &call0,
			AsForceWitnessEpochIndex1: epochIndex1,
		},
	}
}

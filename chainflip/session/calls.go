package session

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Sets the session key(s) of the function caller to `keys`.
// Allows an account to set its session key prior to becoming a validator.
// This doesn't take effect until the next session.
//
// The dispatch origin of this function must be signed.
//
// # <weight>
//   - Complexity: `O(1)`. Actual cost depends on the number of length of
//     `T::Keys::key_ids()` which is fixed.
//   - DbReads: `origin account`, `T::ValidatorIdOf`, `NextKeys`
//   - DbWrites: `origin account`, `NextKeys`
//   - DbReads per key id: `KeyOwner`
//   - DbWrites per key id: `KeyOwner`
//
// # </weight>
func MakeSetKeysCall(keys0 types.SessionKeys, proof1 []byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsSession: true,
		AsSessionField0: &types.PalletSessionPalletCall{
			IsSetKeys:       true,
			AsSetKeysKeys0:  keys0,
			AsSetKeysProof1: proof1,
		},
	}
}

// Removes any session key(s) of the function caller.
//
// This doesn't take effect until the next session.
//
// The dispatch origin of this function must be Signed and the account must be either be
// convertible to a validator ID using the chain's typical addressing system (this usually
// means being a controller account) or directly convertible into a validator ID (which
// usually means being a stash account).
//
// # <weight>
//   - Complexity: `O(1)` in number of key types. Actual cost depends on the number of length
//     of `T::Keys::key_ids()` which is fixed.
//   - DbReads: `T::ValidatorIdOf`, `NextKeys`, `origin account`
//   - DbWrites: `NextKeys`, `origin account`
//   - DbWrites per key id: `KeyOwner`
//
// # </weight>
func MakePurgeKeysCall() types.RuntimeCall {
	return types.RuntimeCall{
		IsSession: true,
		AsSessionField0: &types.PalletSessionPalletCall{
			IsPurgeKeys: true,
		},
	}
}

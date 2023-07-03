package authorship

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Provide a set of uncles.
func MakeSetUnclesCall(newUncles0 []types.Header) types.RuntimeCall {
	return types.RuntimeCall{
		IsAuthorship: true,
		AsAuthorshipField0: &types.PalletAuthorshipPalletCall{
			IsSetUncles:           true,
			AsSetUnclesNewUncles0: newUncles0,
		},
	}
}

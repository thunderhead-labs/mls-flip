package system

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

// Make some on-chain remark.
//
// # <weight>
// - `O(1)`
// # </weight>
func MakeRemarkCall(remark0 []byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsSystem: true,
		AsSystemField0: &types.FrameSystemPalletCall{
			IsRemark:        true,
			AsRemarkRemark0: remark0,
		},
	}
}

// Set the number of pages in the WebAssembly environment's heap.
func MakeSetHeapPagesCall(pages0 uint64) types.RuntimeCall {
	return types.RuntimeCall{
		IsSystem: true,
		AsSystemField0: &types.FrameSystemPalletCall{
			IsSetHeapPages:       true,
			AsSetHeapPagesPages0: pages0,
		},
	}
}

// Set the new runtime code.
//
// # <weight>
//   - `O(C + S)` where `C` length of `code` and `S` complexity of `can_set_code`
//   - 1 call to `can_set_code`: `O(S)` (calls `sp_io::misc::runtime_version` which is
//     expensive).
//   - 1 storage write (codec `O(C)`).
//   - 1 digest item.
//   - 1 event.
//
// The weight of this function is dependent on the runtime, but generally this is very
// expensive. We will treat this as a full block.
// # </weight>
func MakeSetCodeCall(code0 []byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsSystem: true,
		AsSystemField0: &types.FrameSystemPalletCall{
			IsSetCode:      true,
			AsSetCodeCode0: code0,
		},
	}
}

// Set the new runtime code without doing any checks of the given `code`.
//
// # <weight>
// - `O(C)` where `C` length of `code`
// - 1 storage write (codec `O(C)`).
// - 1 digest item.
// - 1 event.
// The weight of this function is dependent on the runtime. We will treat this as a full
// block. # </weight>
func MakeSetCodeWithoutChecksCall(code0 []byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsSystem: true,
		AsSystemField0: &types.FrameSystemPalletCall{
			IsSetCodeWithoutChecks:      true,
			AsSetCodeWithoutChecksCode0: code0,
		},
	}
}

// Set some items of storage.
func MakeSetStorageCall(items0 []types.TupleOfByteSliceByteSlice) types.RuntimeCall {
	return types.RuntimeCall{
		IsSystem: true,
		AsSystemField0: &types.FrameSystemPalletCall{
			IsSetStorage:       true,
			AsSetStorageItems0: items0,
		},
	}
}

// Kill some items from storage.
func MakeKillStorageCall(keys0 [][]byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsSystem: true,
		AsSystemField0: &types.FrameSystemPalletCall{
			IsKillStorage:      true,
			AsKillStorageKeys0: keys0,
		},
	}
}

// Kill all storage items with a key that starts with the given prefix.
//
// **NOTE:** We rely on the Root origin to provide us the number of subkeys under
// the prefix we are removing to accurately calculate the weight of this function.
func MakeKillPrefixCall(prefix0 []byte, subkeys1 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsSystem: true,
		AsSystemField0: &types.FrameSystemPalletCall{
			IsKillPrefix:         true,
			AsKillPrefixPrefix0:  prefix0,
			AsKillPrefixSubkeys1: subkeys1,
		},
	}
}

// Make some on-chain remark and emit event.
func MakeRemarkWithEventCall(remark0 []byte) types.RuntimeCall {
	return types.RuntimeCall{
		IsSystem: true,
		AsSystemField0: &types.FrameSystemPalletCall{
			IsRemarkWithEvent:        true,
			AsRemarkWithEventRemark0: remark0,
		},
	}
}

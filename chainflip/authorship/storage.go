package authorship

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for Uncles id={{false [313]}}
//
//	Uncles
func MakeUnclesStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Authorship", "Uncles")
}

var UnclesResultDefaultBytes, _ = hex.DecodeString("00")

func GetUncles(state state.State, bhash types.Hash) (ret []types1.UncleEntryItem, err error) {
	key, err := MakeUnclesStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(UnclesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetUnclesLatest(state state.State) (ret []types1.UncleEntryItem, err error) {
	key, err := MakeUnclesStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(UnclesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for Author id={{false []}}
//
//	Author of current block.
func MakeAuthorStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Authorship", "Author")
}

func GetAuthor(state state.State, bhash types.Hash) (ret [32]byte, isSome bool, err error) {
	key, err := MakeAuthorStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetAuthorLatest(state state.State) (ret [32]byte, isSome bool, err error) {
	key, err := MakeAuthorStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for DidSetUncles id={{false [120]}}
//
//	Whether uncles were already set in this block.
func MakeDidSetUnclesStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Authorship", "DidSetUncles")
}

var DidSetUnclesResultDefaultBytes, _ = hex.DecodeString("00")

func GetDidSetUncles(state state.State, bhash types.Hash) (ret bool, err error) {
	key, err := MakeDidSetUnclesStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(DidSetUnclesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetDidSetUnclesLatest(state state.State) (ret bool, err error) {
	key, err := MakeDidSetUnclesStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(DidSetUnclesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

package accountroles

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for SwappingEnabled id={{false [120]}}
func MakeSwappingEnabledStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "AccountRoles", "SwappingEnabled")
}

var SwappingEnabledResultDefaultBytes, _ = hex.DecodeString("00")

func GetSwappingEnabled(state state.State, bhash types.Hash) (ret bool, err error) {
	key, err := MakeSwappingEnabledStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SwappingEnabledResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetSwappingEnabledLatest(state state.State) (ret bool, err error) {
	key, err := MakeSwappingEnabledStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SwappingEnabledResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for AccountRoles
func MakeAccountRolesStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "AccountRoles", "AccountRoles", byteArgs...)
}

func GetAccountRoles(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret types1.AccountRole, isSome bool, err error) {
	key, err := MakeAccountRolesStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetAccountRolesLatest(state state.State, byteArray320 [32]byte) (ret types1.AccountRole, isSome bool, err error) {
	key, err := MakeAccountRolesStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

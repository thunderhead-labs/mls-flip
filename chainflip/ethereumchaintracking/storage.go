package ethereumchaintracking

import (
	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for ChainState id={{false [71]}}
//
//	The tracked state of the external chain.
func MakeChainStateStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "EthereumChainTracking", "ChainState")
}

func GetChainState(state state.State, bhash types.Hash) (ret types1.EthereumTrackedData, isSome bool, err error) {
	key, err := MakeChainStateStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetChainStateLatest(state state.State) (ret types1.EthereumTrackedData, isSome bool, err error) {
	key, err := MakeChainStateStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

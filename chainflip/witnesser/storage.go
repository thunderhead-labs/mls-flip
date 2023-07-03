package witnesser

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for Votes
//
//	A lookup mapping (epoch, call_hash) to a bitmask representing the votes for each authority.
func MakeVotesStorageKey(tupleOfUint32ByteArray3210 uint32, tupleOfUint32ByteArray3211 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(tupleOfUint32ByteArray3210)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	encBytes, err = codec.Encode(tupleOfUint32ByteArray3211)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Witnesser", "Votes", byteArgs...)
}

func GetVotes(state state.State, bhash types.Hash, tupleOfUint32ByteArray3210 uint32, tupleOfUint32ByteArray3211 [32]byte) (ret []byte, isSome bool, err error) {
	key, err := MakeVotesStorageKey(tupleOfUint32ByteArray3210, tupleOfUint32ByteArray3211)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetVotesLatest(state state.State, tupleOfUint32ByteArray3210 uint32, tupleOfUint32ByteArray3211 [32]byte) (ret []byte, isSome bool, err error) {
	key, err := MakeVotesStorageKey(tupleOfUint32ByteArray3210, tupleOfUint32ByteArray3211)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for ExtraCallData
//
//	Stores extra call data for later recomposition.
func MakeExtraCallDataStorageKey(tupleOfUint32ByteArray3210 uint32, tupleOfUint32ByteArray3211 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(tupleOfUint32ByteArray3210)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	encBytes, err = codec.Encode(tupleOfUint32ByteArray3211)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Witnesser", "ExtraCallData", byteArgs...)
}

func GetExtraCallData(state state.State, bhash types.Hash, tupleOfUint32ByteArray3210 uint32, tupleOfUint32ByteArray3211 [32]byte) (ret [][]byte, isSome bool, err error) {
	key, err := MakeExtraCallDataStorageKey(tupleOfUint32ByteArray3210, tupleOfUint32ByteArray3211)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetExtraCallDataLatest(state state.State, tupleOfUint32ByteArray3210 uint32, tupleOfUint32ByteArray3211 [32]byte) (ret [][]byte, isSome bool, err error) {
	key, err := MakeExtraCallDataStorageKey(tupleOfUint32ByteArray3210, tupleOfUint32ByteArray3211)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for CallHashExecuted
//
//	A flag indicating that the CallHash has been executed.
func MakeCallHashExecutedStorageKey(tupleOfUint32ByteArray3210 uint32, tupleOfUint32ByteArray3211 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(tupleOfUint32ByteArray3210)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	encBytes, err = codec.Encode(tupleOfUint32ByteArray3211)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Witnesser", "CallHashExecuted", byteArgs...)
}

func GetCallHashExecuted(state state.State, bhash types.Hash, tupleOfUint32ByteArray3210 uint32, tupleOfUint32ByteArray3211 [32]byte) (ret struct{}, isSome bool, err error) {
	key, err := MakeCallHashExecutedStorageKey(tupleOfUint32ByteArray3210, tupleOfUint32ByteArray3211)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetCallHashExecutedLatest(state state.State, tupleOfUint32ByteArray3210 uint32, tupleOfUint32ByteArray3211 [32]byte) (ret struct{}, isSome bool, err error) {
	key, err := MakeCallHashExecutedStorageKey(tupleOfUint32ByteArray3210, tupleOfUint32ByteArray3211)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for EpochsToCull id={{false [179]}}
//
//	This stores (expired) epochs that needs to have its data culled.
func MakeEpochsToCullStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Witnesser", "EpochsToCull")
}

var EpochsToCullResultDefaultBytes, _ = hex.DecodeString("00")

func GetEpochsToCull(state state.State, bhash types.Hash) (ret []uint32, err error) {
	key, err := MakeEpochsToCullStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EpochsToCullResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetEpochsToCullLatest(state state.State) (ret []uint32, err error) {
	key, err := MakeEpochsToCullStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EpochsToCullResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

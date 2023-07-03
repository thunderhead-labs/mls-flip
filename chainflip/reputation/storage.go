package reputation

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for AccrualRatio id={{false [332]}}
//
//	The ratio at which one accrues Reputation points in exchange for online credits
func MakeAccrualRatioStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Reputation", "AccrualRatio")
}

var AccrualRatioResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetAccrualRatio(state state.State, bhash types.Hash) (ret types1.TupleOfInt32Uint32, err error) {
	key, err := MakeAccrualRatioStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(AccrualRatioResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetAccrualRatioLatest(state state.State) (ret types1.TupleOfInt32Uint32, err error) {
	key, err := MakeAccrualRatioStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(AccrualRatioResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for Reputations
//
//	Reputation trackers for each node
func MakeReputationsStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Reputation", "Reputations", byteArgs...)
}

var ReputationsResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetReputations(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret types1.ReputationTracker, err error) {
	key, err := MakeReputationsStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ReputationsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetReputationsLatest(state state.State, byteArray320 [32]byte) (ret types1.ReputationTracker, err error) {
	key, err := MakeReputationsStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ReputationsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for Suspensions
//
//	Suspension tracking storage for each offence.
func MakeSuspensionsStorageKey(offence0 types1.Offence) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(offence0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Reputation", "Suspensions", byteArgs...)
}

var SuspensionsResultDefaultBytes, _ = hex.DecodeString("00")

func GetSuspensions(state state.State, bhash types.Hash, offence0 types1.Offence) (ret []types1.TupleOfUint32ByteArray322, err error) {
	key, err := MakeSuspensionsStorageKey(offence0)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SuspensionsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetSuspensionsLatest(state state.State, offence0 types1.Offence) (ret []types1.TupleOfUint32ByteArray322, err error) {
	key, err := MakeSuspensionsStorageKey(offence0)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SuspensionsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for Penalties
//
//	The penalty to be applied for each offence.
func MakePenaltiesStorageKey(offence0 types1.Offence) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(offence0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Reputation", "Penalties", byteArgs...)
}

var PenaltiesResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetPenalties(state state.State, bhash types.Hash, offence0 types1.Offence) (ret types1.Penalty, err error) {
	key, err := MakePenaltiesStorageKey(offence0)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(PenaltiesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetPenaltiesLatest(state state.State, offence0 types1.Offence) (ret types1.Penalty, err error) {
	key, err := MakePenaltiesStorageKey(offence0)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(PenaltiesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for OffenceTimeSlotTracker
//
//	The time slot in which an offence has been reported. Only applies to offences that are
//	reported via the [ChainflipOffenceReportingAdapter].
func MakeOffenceTimeSlotTrackerStorageKey(byteSlice0 []byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteSlice0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Reputation", "OffenceTimeSlotTracker", byteArgs...)
}

func GetOffenceTimeSlotTracker(state state.State, bhash types.Hash, byteSlice0 []byte) (ret []byte, isSome bool, err error) {
	key, err := MakeOffenceTimeSlotTrackerStorageKey(byteSlice0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetOffenceTimeSlotTrackerLatest(state state.State, byteSlice0 []byte) (ret []byte, isSome bool, err error) {
	key, err := MakeOffenceTimeSlotTrackerStorageKey(byteSlice0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for LastHeartbeat
//
//	The last block numbers at which validators submitted a heartbeat.
func MakeLastHeartbeatStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Reputation", "LastHeartbeat", byteArgs...)
}

func GetLastHeartbeat(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret uint32, isSome bool, err error) {
	key, err := MakeLastHeartbeatStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetLastHeartbeatLatest(state state.State, byteArray320 [32]byte) (ret uint32, isSome bool, err error) {
	key, err := MakeLastHeartbeatStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

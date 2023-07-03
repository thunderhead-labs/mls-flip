package swapping

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for SwapQueue id={{false [408]}}
//
//	Scheduled Swaps
func MakeSwapQueueStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Swapping", "SwapQueue")
}

var SwapQueueResultDefaultBytes, _ = hex.DecodeString("00")

func GetSwapQueue(state state.State, bhash types.Hash) (ret []types1.Swap, err error) {
	key, err := MakeSwapQueueStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SwapQueueResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetSwapQueueLatest(state state.State) (ret []types1.Swap, err error) {
	key, err := MakeSwapQueueStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SwapQueueResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for SwapIdCounter id={{false [9]}}
//
//	SwapId Counter
func MakeSwapIdCounterStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Swapping", "SwapIdCounter")
}

var SwapIdCounterResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetSwapIdCounter(state state.State, bhash types.Hash) (ret uint64, err error) {
	key, err := MakeSwapIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SwapIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetSwapIdCounterLatest(state state.State) (ret uint64, err error) {
	key, err := MakeSwapIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SwapIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for EarnedBrokerFees
//
//	Earned Fees by Brokers
func MakeEarnedBrokerFeesStorageKey(tupleOfByteArray32Asset10 [32]byte, tupleOfByteArray32Asset11 types1.Asset1) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(tupleOfByteArray32Asset10)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	encBytes, err = codec.Encode(tupleOfByteArray32Asset11)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Swapping", "EarnedBrokerFees", byteArgs...)
}

var EarnedBrokerFeesResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetEarnedBrokerFees(state state.State, bhash types.Hash, tupleOfByteArray32Asset10 [32]byte, tupleOfByteArray32Asset11 types1.Asset1) (ret types.U128, err error) {
	key, err := MakeEarnedBrokerFeesStorageKey(tupleOfByteArray32Asset10, tupleOfByteArray32Asset11)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EarnedBrokerFeesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetEarnedBrokerFeesLatest(state state.State, tupleOfByteArray32Asset10 [32]byte, tupleOfByteArray32Asset11 types1.Asset1) (ret types.U128, err error) {
	key, err := MakeEarnedBrokerFeesStorageKey(tupleOfByteArray32Asset10, tupleOfByteArray32Asset11)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EarnedBrokerFeesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CcmIdCounter id={{false [9]}}
//
//	Cross chain messages Counter
func MakeCcmIdCounterStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Swapping", "CcmIdCounter")
}

var CcmIdCounterResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetCcmIdCounter(state state.State, bhash types.Hash) (ret uint64, err error) {
	key, err := MakeCcmIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CcmIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCcmIdCounterLatest(state state.State) (ret uint64, err error) {
	key, err := MakeCcmIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CcmIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CcmGasBudget
//
//	Storage for storing gas budget for each CCM.
func MakeCcmGasBudgetStorageKey(uint640 uint64) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint640)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Swapping", "CcmGasBudget", byteArgs...)
}

func GetCcmGasBudget(state state.State, bhash types.Hash, uint640 uint64) (ret types1.TupleOfAsset1U128, isSome bool, err error) {
	key, err := MakeCcmGasBudgetStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetCcmGasBudgetLatest(state state.State, uint640 uint64) (ret types1.TupleOfAsset1U128, isSome bool, err error) {
	key, err := MakeCcmGasBudgetStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for SwapTTL id={{false [4]}}
//
//	Stores the swap TTL in blocks.
func MakeSwapTTLStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Swapping", "SwapTTL")
}

var SwapTTLResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetSwapTTL(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeSwapTTLStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SwapTTLResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetSwapTTLLatest(state state.State) (ret uint32, err error) {
	key, err := MakeSwapTTLStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SwapTTLResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for PendingCcms
//
//	Storage for storing CCMs pending assets to be swapped.
func MakePendingCcmsStorageKey(uint640 uint64) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint640)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Swapping", "PendingCcms", byteArgs...)
}

func GetPendingCcms(state state.State, bhash types.Hash, uint640 uint64) (ret types1.CcmSwap, isSome bool, err error) {
	key, err := MakePendingCcmsStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetPendingCcmsLatest(state state.State, uint640 uint64) (ret types1.CcmSwap, isSome bool, err error) {
	key, err := MakePendingCcmsStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for SwapChannelExpiries
//
//	For a given block number, stores the list of swap channels that expire at that block.
func MakeSwapChannelExpiriesStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Swapping", "SwapChannelExpiries", byteArgs...)
}

var SwapChannelExpiriesResultDefaultBytes, _ = hex.DecodeString("00")

func GetSwapChannelExpiries(state state.State, bhash types.Hash, uint320 uint32) (ret []types1.TupleOfUint64ForeignChainAddress, err error) {
	key, err := MakeSwapChannelExpiriesStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SwapChannelExpiriesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetSwapChannelExpiriesLatest(state state.State, uint320 uint32) (ret []types1.TupleOfUint64ForeignChainAddress, err error) {
	key, err := MakeSwapChannelExpiriesStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SwapChannelExpiriesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CcmOutputs
//
//	Tracks the outputs of Ccm swaps.
func MakeCcmOutputsStorageKey(uint640 uint64) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint640)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Swapping", "CcmOutputs", byteArgs...)
}

func GetCcmOutputs(state state.State, bhash types.Hash, uint640 uint64) (ret types1.CcmSwapOutput, isSome bool, err error) {
	key, err := MakeCcmOutputsStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetCcmOutputsLatest(state state.State, uint640 uint64) (ret types1.CcmSwapOutput, isSome bool, err error) {
	key, err := MakeCcmOutputsStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for MinimumSwapAmount
//
//	Minimum swap amount for each asset.
func MakeMinimumSwapAmountStorageKey(asset10 types1.Asset1) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(asset10)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Swapping", "MinimumSwapAmount", byteArgs...)
}

var MinimumSwapAmountResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetMinimumSwapAmount(state state.State, bhash types.Hash, asset10 types1.Asset1) (ret types.U128, err error) {
	key, err := MakeMinimumSwapAmountStorageKey(asset10)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(MinimumSwapAmountResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetMinimumSwapAmountLatest(state state.State, asset10 types1.Asset1) (ret types.U128, err error) {
	key, err := MakeMinimumSwapAmountStorageKey(asset10)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(MinimumSwapAmountResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for MinimumCcmGasBudget
//
//	Minimum gas budget allowed for Cross chain messages.
func MakeMinimumCcmGasBudgetStorageKey(asset10 types1.Asset1) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(asset10)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Swapping", "MinimumCcmGasBudget", byteArgs...)
}

var MinimumCcmGasBudgetResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetMinimumCcmGasBudget(state state.State, bhash types.Hash, asset10 types1.Asset1) (ret types.U128, err error) {
	key, err := MakeMinimumCcmGasBudgetStorageKey(asset10)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(MinimumCcmGasBudgetResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetMinimumCcmGasBudgetLatest(state state.State, asset10 types1.Asset1) (ret types.U128, err error) {
	key, err := MakeMinimumCcmGasBudgetStorageKey(asset10)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(MinimumCcmGasBudgetResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CollectedRejectedFunds
//
//	Fund accrued from rejected swap and CCM calls.
func MakeCollectedRejectedFundsStorageKey(asset10 types1.Asset1) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(asset10)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Swapping", "CollectedRejectedFunds", byteArgs...)
}

var CollectedRejectedFundsResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetCollectedRejectedFunds(state state.State, bhash types.Hash, asset10 types1.Asset1) (ret types.U128, err error) {
	key, err := MakeCollectedRejectedFundsStorageKey(asset10)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CollectedRejectedFundsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCollectedRejectedFundsLatest(state state.State, asset10 types1.Asset1) (ret types.U128, err error) {
	key, err := MakeCollectedRejectedFundsStorageKey(asset10)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CollectedRejectedFundsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

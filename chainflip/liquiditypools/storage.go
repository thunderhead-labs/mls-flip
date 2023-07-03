package liquiditypools

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types1 "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for Pools
//
//	Pools are indexed by single asset since USDC is implicit.
//	The STABLE_ASSET is always PoolSide::Asset1
func MakePoolsStorageKey(asset10 types.Asset1) (types1.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(asset10)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types1.CreateStorageKey(&types.Meta, "LiquidityPools", "Pools", byteArgs...)
}

func GetPools(state state.State, bhash types1.Hash, asset10 types.Asset1) (ret types.Pool, isSome bool, err error) {
	key, err := MakePoolsStorageKey(asset10)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetPoolsLatest(state state.State, asset10 types.Asset1) (ret types.Pool, isSome bool, err error) {
	key, err := MakePoolsStorageKey(asset10)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for FlipToBurn id={{false [38]}}
//
//	FLIP ready to be burned.
func MakeFlipToBurnStorageKey() (types1.StorageKey, error) {
	return types1.CreateStorageKey(&types.Meta, "LiquidityPools", "FlipToBurn")
}

var FlipToBurnResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetFlipToBurn(state state.State, bhash types1.Hash) (ret types1.U128, err error) {
	key, err := MakeFlipToBurnStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(FlipToBurnResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetFlipToBurnLatest(state state.State) (ret types1.U128, err error) {
	key, err := MakeFlipToBurnStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(FlipToBurnResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for FlipBuyInterval id={{false [4]}}
//
//	Interval at which we buy FLIP in order to burn it.
func MakeFlipBuyIntervalStorageKey() (types1.StorageKey, error) {
	return types1.CreateStorageKey(&types.Meta, "LiquidityPools", "FlipBuyInterval")
}

var FlipBuyIntervalResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetFlipBuyInterval(state state.State, bhash types1.Hash) (ret uint32, err error) {
	key, err := MakeFlipBuyIntervalStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(FlipBuyIntervalResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetFlipBuyIntervalLatest(state state.State) (ret uint32, err error) {
	key, err := MakeFlipBuyIntervalStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(FlipBuyIntervalResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CollectedNetworkFee id={{false [38]}}
//
//	Network fees, in USDC terms, that have been collected and are ready to be converted to FLIP.
func MakeCollectedNetworkFeeStorageKey() (types1.StorageKey, error) {
	return types1.CreateStorageKey(&types.Meta, "LiquidityPools", "CollectedNetworkFee")
}

var CollectedNetworkFeeResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetCollectedNetworkFee(state state.State, bhash types1.Hash) (ret types1.U128, err error) {
	key, err := MakeCollectedNetworkFeeStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CollectedNetworkFeeResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCollectedNetworkFeeLatest(state state.State) (ret types1.U128, err error) {
	key, err := MakeCollectedNetworkFeeStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CollectedNetworkFeeResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

package liquidityprovider

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types1 "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for FreeBalances
//
//	Storage for user's free balances/ DoubleMap: (AccountId, Asset) => Balance
func MakeFreeBalancesStorageKey(tupleOfByteArray32Asset10 [32]byte, tupleOfByteArray32Asset11 types.Asset1) (types1.StorageKey, error) {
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
	return types1.CreateStorageKey(&types.Meta, "LiquidityProvider", "FreeBalances", byteArgs...)
}

func GetFreeBalances(state state.State, bhash types1.Hash, tupleOfByteArray32Asset10 [32]byte, tupleOfByteArray32Asset11 types.Asset1) (ret types1.U128, isSome bool, err error) {
	key, err := MakeFreeBalancesStorageKey(tupleOfByteArray32Asset10, tupleOfByteArray32Asset11)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetFreeBalancesLatest(state state.State, tupleOfByteArray32Asset10 [32]byte, tupleOfByteArray32Asset11 types.Asset1) (ret types1.U128, isSome bool, err error) {
	key, err := MakeFreeBalancesStorageKey(tupleOfByteArray32Asset10, tupleOfByteArray32Asset11)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for LiquidityChannelExpiries
//
//	For a given block number, stores the list of liquidity deposit channels that expire at that
//	block.
func MakeLiquidityChannelExpiriesStorageKey(uint320 uint32) (types1.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types1.CreateStorageKey(&types.Meta, "LiquidityProvider", "LiquidityChannelExpiries", byteArgs...)
}

var LiquidityChannelExpiriesResultDefaultBytes, _ = hex.DecodeString("00")

func GetLiquidityChannelExpiries(state state.State, bhash types1.Hash, uint320 uint32) (ret []types.TupleOfUint64ForeignChainAddress, err error) {
	key, err := MakeLiquidityChannelExpiriesStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(LiquidityChannelExpiriesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetLiquidityChannelExpiriesLatest(state state.State, uint320 uint32) (ret []types.TupleOfUint64ForeignChainAddress, err error) {
	key, err := MakeLiquidityChannelExpiriesStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(LiquidityChannelExpiriesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for LpTTL id={{false [4]}}
//
//	The TTL for liquidity channels.
func MakeLpTTLStorageKey() (types1.StorageKey, error) {
	return types1.CreateStorageKey(&types.Meta, "LiquidityProvider", "LpTTL")
}

var LpTTLResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetLpTTL(state state.State, bhash types1.Hash) (ret uint32, err error) {
	key, err := MakeLpTTLStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(LpTTLResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetLpTTLLatest(state state.State) (ret uint32, err error) {
	key, err := MakeLpTTLStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(LpTTLResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

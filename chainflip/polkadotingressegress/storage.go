package polkadotingressegress

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for DepositAddressDetailsLookup
func MakeDepositAddressDetailsLookupStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotIngressEgress", "DepositAddressDetailsLookup", byteArgs...)
}

func GetDepositAddressDetailsLookup(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret types1.DepositAddressDetails1, isSome bool, err error) {
	key, err := MakeDepositAddressDetailsLookupStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetDepositAddressDetailsLookupLatest(state state.State, byteArray320 [32]byte) (ret types1.DepositAddressDetails1, isSome bool, err error) {
	key, err := MakeDepositAddressDetailsLookupStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for ChannelActions
func MakeChannelActionsStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotIngressEgress", "ChannelActions", byteArgs...)
}

func GetChannelActions(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret types1.ChannelAction, isSome bool, err error) {
	key, err := MakeChannelActionsStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetChannelActionsLatest(state state.State, byteArray320 [32]byte) (ret types1.ChannelAction, isSome bool, err error) {
	key, err := MakeChannelActionsStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for ChannelIdCounter id={{false [9]}}
//
//	Stores the latest channel id used to generate an address.
func MakeChannelIdCounterStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotIngressEgress", "ChannelIdCounter")
}

var ChannelIdCounterResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetChannelIdCounter(state state.State, bhash types.Hash) (ret uint64, err error) {
	key, err := MakeChannelIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ChannelIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetChannelIdCounterLatest(state state.State) (ret uint64, err error) {
	key, err := MakeChannelIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ChannelIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for EgressIdCounter id={{false [9]}}
//
//	Stores the latest egress id used to generate an address.
func MakeEgressIdCounterStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotIngressEgress", "EgressIdCounter")
}

var EgressIdCounterResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetEgressIdCounter(state state.State, bhash types.Hash) (ret uint64, err error) {
	key, err := MakeEgressIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EgressIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetEgressIdCounterLatest(state state.State) (ret uint64, err error) {
	key, err := MakeEgressIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EgressIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for ScheduledEgressFetchOrTransfer id={{false [429]}}
//
//	Scheduled fetch and egress for the Ethereum chain.
func MakeScheduledEgressFetchOrTransferStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotIngressEgress", "ScheduledEgressFetchOrTransfer")
}

var ScheduledEgressFetchOrTransferResultDefaultBytes, _ = hex.DecodeString("00")

func GetScheduledEgressFetchOrTransfer(state state.State, bhash types.Hash) (ret []types1.FetchOrTransfer1, err error) {
	key, err := MakeScheduledEgressFetchOrTransferStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ScheduledEgressFetchOrTransferResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetScheduledEgressFetchOrTransferLatest(state state.State) (ret []types1.FetchOrTransfer1, err error) {
	key, err := MakeScheduledEgressFetchOrTransferStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ScheduledEgressFetchOrTransferResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for ScheduledEgressCcm id={{false [431]}}
//
//	Scheduled cross chain messages for the Ethereum chain.
func MakeScheduledEgressCcmStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotIngressEgress", "ScheduledEgressCcm")
}

var ScheduledEgressCcmResultDefaultBytes, _ = hex.DecodeString("00")

func GetScheduledEgressCcm(state state.State, bhash types.Hash) (ret []types1.CrossChainMessage1, err error) {
	key, err := MakeScheduledEgressCcmStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ScheduledEgressCcmResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetScheduledEgressCcmLatest(state state.State) (ret []types1.CrossChainMessage1, err error) {
	key, err := MakeScheduledEgressCcmStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ScheduledEgressCcmResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for DisabledEgressAssets
//
//	Stores the list of assets that are not allowed to be egressed.
func MakeDisabledEgressAssetsStorageKey(asset20 types1.Asset2) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(asset20)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotIngressEgress", "DisabledEgressAssets", byteArgs...)
}

func GetDisabledEgressAssets(state state.State, bhash types.Hash, asset20 types1.Asset2) (ret struct{}, isSome bool, err error) {
	key, err := MakeDisabledEgressAssetsStorageKey(asset20)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetDisabledEgressAssetsLatest(state state.State, asset20 types1.Asset2) (ret struct{}, isSome bool, err error) {
	key, err := MakeDisabledEgressAssetsStorageKey(asset20)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for AddressPool
//
//	Stores a pool of addresses that is available for use together with the channel id.
func MakeAddressPoolStorageKey(uint640 uint64) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint640)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotIngressEgress", "AddressPool", byteArgs...)
}

func GetAddressPool(state state.State, bhash types.Hash, uint640 uint64) (ret [32]byte, isSome bool, err error) {
	key, err := MakeAddressPoolStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetAddressPoolLatest(state state.State, uint640 uint64) (ret [32]byte, isSome bool, err error) {
	key, err := MakeAddressPoolStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for AddressStatus
//
//	Stores the status of an address.
func MakeAddressStatusStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotIngressEgress", "AddressStatus", byteArgs...)
}

var AddressStatusResultDefaultBytes, _ = hex.DecodeString("01")

func GetAddressStatus(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret types1.DeploymentStatus, err error) {
	key, err := MakeAddressStatusStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(AddressStatusResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetAddressStatusLatest(state state.State, byteArray320 [32]byte) (ret types1.DeploymentStatus, err error) {
	key, err := MakeAddressStatusStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(AddressStatusResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for FetchParamDetails
//
//	Map of channel id to the deposit fetch parameters.
func MakeFetchParamDetailsStorageKey(uint640 uint64) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint640)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotIngressEgress", "FetchParamDetails", byteArgs...)
}

func GetFetchParamDetails(state state.State, bhash types.Hash, uint640 uint64) (ret types1.TupleOfUint64ByteArray32, isSome bool, err error) {
	key, err := MakeFetchParamDetailsStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetFetchParamDetailsLatest(state state.State, uint640 uint64) (ret types1.TupleOfUint64ByteArray32, isSome bool, err error) {
	key, err := MakeFetchParamDetailsStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for MinimumDeposit
//
//	Defines the minimum amount of Deposit allowed for each asset.
func MakeMinimumDepositStorageKey(asset20 types1.Asset2) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(asset20)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotIngressEgress", "MinimumDeposit", byteArgs...)
}

var MinimumDepositResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetMinimumDeposit(state state.State, bhash types.Hash, asset20 types1.Asset2) (ret types.U128, err error) {
	key, err := MakeMinimumDepositStorageKey(asset20)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(MinimumDepositResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetMinimumDepositLatest(state state.State, asset20 types1.Asset2) (ret types.U128, err error) {
	key, err := MakeMinimumDepositStorageKey(asset20)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(MinimumDepositResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

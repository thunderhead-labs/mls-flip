package bitcoiningressegress

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for DepositAddressDetailsLookup
func MakeDepositAddressDetailsLookupStorageKey(byteSlice0 []byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteSlice0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "BitcoinIngressEgress", "DepositAddressDetailsLookup", byteArgs...)
}

func GetDepositAddressDetailsLookup(state state.State, bhash types.Hash, byteSlice0 []byte) (ret types1.DepositAddressDetails2, isSome bool, err error) {
	key, err := MakeDepositAddressDetailsLookupStorageKey(byteSlice0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetDepositAddressDetailsLookupLatest(state state.State, byteSlice0 []byte) (ret types1.DepositAddressDetails2, isSome bool, err error) {
	key, err := MakeDepositAddressDetailsLookupStorageKey(byteSlice0)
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
func MakeChannelActionsStorageKey(byteSlice0 []byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteSlice0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "BitcoinIngressEgress", "ChannelActions", byteArgs...)
}

func GetChannelActions(state state.State, bhash types.Hash, byteSlice0 []byte) (ret types1.ChannelAction, isSome bool, err error) {
	key, err := MakeChannelActionsStorageKey(byteSlice0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetChannelActionsLatest(state state.State, byteSlice0 []byte) (ret types1.ChannelAction, isSome bool, err error) {
	key, err := MakeChannelActionsStorageKey(byteSlice0)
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
	return types.CreateStorageKey(&types1.Meta, "BitcoinIngressEgress", "ChannelIdCounter")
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
	return types.CreateStorageKey(&types1.Meta, "BitcoinIngressEgress", "EgressIdCounter")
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

// Make a storage key for ScheduledEgressFetchOrTransfer id={{false [435]}}
//
//	Scheduled fetch and egress for the Ethereum chain.
func MakeScheduledEgressFetchOrTransferStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "BitcoinIngressEgress", "ScheduledEgressFetchOrTransfer")
}

var ScheduledEgressFetchOrTransferResultDefaultBytes, _ = hex.DecodeString("00")

func GetScheduledEgressFetchOrTransfer(state state.State, bhash types.Hash) (ret []types1.FetchOrTransfer2, err error) {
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

func GetScheduledEgressFetchOrTransferLatest(state state.State) (ret []types1.FetchOrTransfer2, err error) {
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

// Make a storage key for ScheduledEgressCcm id={{false [437]}}
//
//	Scheduled cross chain messages for the Ethereum chain.
func MakeScheduledEgressCcmStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "BitcoinIngressEgress", "ScheduledEgressCcm")
}

var ScheduledEgressCcmResultDefaultBytes, _ = hex.DecodeString("00")

func GetScheduledEgressCcm(state state.State, bhash types.Hash) (ret []types1.CrossChainMessage2, err error) {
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

func GetScheduledEgressCcmLatest(state state.State) (ret []types1.CrossChainMessage2, err error) {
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
func MakeDisabledEgressAssetsStorageKey(asset30 types1.Asset3) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(asset30)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "BitcoinIngressEgress", "DisabledEgressAssets", byteArgs...)
}

func GetDisabledEgressAssets(state state.State, bhash types.Hash, asset30 types1.Asset3) (ret struct{}, isSome bool, err error) {
	key, err := MakeDisabledEgressAssetsStorageKey(asset30)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetDisabledEgressAssetsLatest(state state.State, asset30 types1.Asset3) (ret struct{}, isSome bool, err error) {
	key, err := MakeDisabledEgressAssetsStorageKey(asset30)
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
	return types.CreateStorageKey(&types1.Meta, "BitcoinIngressEgress", "AddressPool", byteArgs...)
}

func GetAddressPool(state state.State, bhash types.Hash, uint640 uint64) (ret []byte, isSome bool, err error) {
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

func GetAddressPoolLatest(state state.State, uint640 uint64) (ret []byte, isSome bool, err error) {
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
func MakeAddressStatusStorageKey(byteSlice0 []byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteSlice0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "BitcoinIngressEgress", "AddressStatus", byteArgs...)
}

var AddressStatusResultDefaultBytes, _ = hex.DecodeString("01")

func GetAddressStatus(state state.State, bhash types.Hash, byteSlice0 []byte) (ret types1.DeploymentStatus, err error) {
	key, err := MakeAddressStatusStorageKey(byteSlice0)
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

func GetAddressStatusLatest(state state.State, byteSlice0 []byte) (ret types1.DeploymentStatus, err error) {
	key, err := MakeAddressStatusStorageKey(byteSlice0)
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
	return types.CreateStorageKey(&types1.Meta, "BitcoinIngressEgress", "FetchParamDetails", byteArgs...)
}

func GetFetchParamDetails(state state.State, bhash types.Hash, uint640 uint64) (ret types1.TupleOfUint64ByteSlice, isSome bool, err error) {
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

func GetFetchParamDetailsLatest(state state.State, uint640 uint64) (ret types1.TupleOfUint64ByteSlice, isSome bool, err error) {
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
func MakeMinimumDepositStorageKey(asset30 types1.Asset3) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(asset30)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "BitcoinIngressEgress", "MinimumDeposit", byteArgs...)
}

var MinimumDepositResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetMinimumDeposit(state state.State, bhash types.Hash, asset30 types1.Asset3) (ret uint64, err error) {
	key, err := MakeMinimumDepositStorageKey(asset30)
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

func GetMinimumDepositLatest(state state.State, asset30 types1.Asset3) (ret uint64, err error) {
	key, err := MakeMinimumDepositStorageKey(asset30)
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

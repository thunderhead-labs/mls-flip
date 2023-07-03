package ethereumingressegress

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for DepositAddressDetailsLookup
func MakeDepositAddressDetailsLookupStorageKey(byteArray200 [20]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray200)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumIngressEgress", "DepositAddressDetailsLookup", byteArgs...)
}

func GetDepositAddressDetailsLookup(state state.State, bhash types.Hash, byteArray200 [20]byte) (ret types1.DepositAddressDetails, isSome bool, err error) {
	key, err := MakeDepositAddressDetailsLookupStorageKey(byteArray200)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetDepositAddressDetailsLookupLatest(state state.State, byteArray200 [20]byte) (ret types1.DepositAddressDetails, isSome bool, err error) {
	key, err := MakeDepositAddressDetailsLookupStorageKey(byteArray200)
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
func MakeChannelActionsStorageKey(byteArray200 [20]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray200)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumIngressEgress", "ChannelActions", byteArgs...)
}

func GetChannelActions(state state.State, bhash types.Hash, byteArray200 [20]byte) (ret types1.ChannelAction, isSome bool, err error) {
	key, err := MakeChannelActionsStorageKey(byteArray200)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetChannelActionsLatest(state state.State, byteArray200 [20]byte) (ret types1.ChannelAction, isSome bool, err error) {
	key, err := MakeChannelActionsStorageKey(byteArray200)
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
	return types.CreateStorageKey(&types1.Meta, "EthereumIngressEgress", "ChannelIdCounter")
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
	return types.CreateStorageKey(&types1.Meta, "EthereumIngressEgress", "EgressIdCounter")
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

// Make a storage key for ScheduledEgressFetchOrTransfer id={{false [422]}}
//
//	Scheduled fetch and egress for the Ethereum chain.
func MakeScheduledEgressFetchOrTransferStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "EthereumIngressEgress", "ScheduledEgressFetchOrTransfer")
}

var ScheduledEgressFetchOrTransferResultDefaultBytes, _ = hex.DecodeString("00")

func GetScheduledEgressFetchOrTransfer(state state.State, bhash types.Hash) (ret []types1.FetchOrTransfer, err error) {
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

func GetScheduledEgressFetchOrTransferLatest(state state.State) (ret []types1.FetchOrTransfer, err error) {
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

// Make a storage key for ScheduledEgressCcm id={{false [424]}}
//
//	Scheduled cross chain messages for the Ethereum chain.
func MakeScheduledEgressCcmStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "EthereumIngressEgress", "ScheduledEgressCcm")
}

var ScheduledEgressCcmResultDefaultBytes, _ = hex.DecodeString("00")

func GetScheduledEgressCcm(state state.State, bhash types.Hash) (ret []types1.CrossChainMessage, err error) {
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

func GetScheduledEgressCcmLatest(state state.State) (ret []types1.CrossChainMessage, err error) {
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
func MakeDisabledEgressAssetsStorageKey(asset0 types1.Asset) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(asset0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumIngressEgress", "DisabledEgressAssets", byteArgs...)
}

func GetDisabledEgressAssets(state state.State, bhash types.Hash, asset0 types1.Asset) (ret struct{}, isSome bool, err error) {
	key, err := MakeDisabledEgressAssetsStorageKey(asset0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetDisabledEgressAssetsLatest(state state.State, asset0 types1.Asset) (ret struct{}, isSome bool, err error) {
	key, err := MakeDisabledEgressAssetsStorageKey(asset0)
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
	return types.CreateStorageKey(&types1.Meta, "EthereumIngressEgress", "AddressPool", byteArgs...)
}

func GetAddressPool(state state.State, bhash types.Hash, uint640 uint64) (ret [20]byte, isSome bool, err error) {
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

func GetAddressPoolLatest(state state.State, uint640 uint64) (ret [20]byte, isSome bool, err error) {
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
func MakeAddressStatusStorageKey(byteArray200 [20]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray200)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumIngressEgress", "AddressStatus", byteArgs...)
}

var AddressStatusResultDefaultBytes, _ = hex.DecodeString("01")

func GetAddressStatus(state state.State, bhash types.Hash, byteArray200 [20]byte) (ret types1.DeploymentStatus, err error) {
	key, err := MakeAddressStatusStorageKey(byteArray200)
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

func GetAddressStatusLatest(state state.State, byteArray200 [20]byte) (ret types1.DeploymentStatus, err error) {
	key, err := MakeAddressStatusStorageKey(byteArray200)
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
	return types.CreateStorageKey(&types1.Meta, "EthereumIngressEgress", "FetchParamDetails", byteArgs...)
}

func GetFetchParamDetails(state state.State, bhash types.Hash, uint640 uint64) (ret types1.TupleOfEthereumChannelIdByteArray20, isSome bool, err error) {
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

func GetFetchParamDetailsLatest(state state.State, uint640 uint64) (ret types1.TupleOfEthereumChannelIdByteArray20, isSome bool, err error) {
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
func MakeMinimumDepositStorageKey(asset0 types1.Asset) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(asset0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumIngressEgress", "MinimumDeposit", byteArgs...)
}

var MinimumDepositResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetMinimumDeposit(state state.State, bhash types.Hash, asset0 types1.Asset) (ret types.U128, err error) {
	key, err := MakeMinimumDepositStorageKey(asset0)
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

func GetMinimumDepositLatest(state state.State, asset0 types1.Asset) (ret types.U128, err error) {
	key, err := MakeMinimumDepositStorageKey(asset0)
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

package polkadotthresholdsigner

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for ThresholdSignatureRequestIdCounter id={{false [4]}}
//
//	A counter to generate fresh request ids.
func MakeThresholdSignatureRequestIdCounterStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotThresholdSigner", "ThresholdSignatureRequestIdCounter")
}

var ThresholdSignatureRequestIdCounterResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetThresholdSignatureRequestIdCounter(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeThresholdSignatureRequestIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ThresholdSignatureRequestIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetThresholdSignatureRequestIdCounterLatest(state state.State) (ret uint32, err error) {
	key, err := MakeThresholdSignatureRequestIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ThresholdSignatureRequestIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for PendingCeremonies
//
//	Stores the context required for processing live ceremonies.
func MakePendingCeremoniesStorageKey(uint640 uint64) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint640)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotThresholdSigner", "PendingCeremonies", byteArgs...)
}

func GetPendingCeremonies(state state.State, bhash types.Hash, uint640 uint64) (ret types1.CeremonyContext1, isSome bool, err error) {
	key, err := MakePendingCeremoniesStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetPendingCeremoniesLatest(state state.State, uint640 uint64) (ret types1.CeremonyContext1, isSome bool, err error) {
	key, err := MakePendingCeremoniesStorageKey(uint640)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for PendingRequestInstructions
func MakePendingRequestInstructionsStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotThresholdSigner", "PendingRequestInstructions", byteArgs...)
}

func GetPendingRequestInstructions(state state.State, bhash types.Hash, uint320 uint32) (ret types1.RequestInstruction1, isSome bool, err error) {
	key, err := MakePendingRequestInstructionsStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetPendingRequestInstructionsLatest(state state.State, uint320 uint32) (ret types1.RequestInstruction1, isSome bool, err error) {
	key, err := MakePendingRequestInstructionsStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for RequestCallback
//
//	Callbacks to be dispatched when a request is fulfilled.
func MakeRequestCallbackStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotThresholdSigner", "RequestCallback", byteArgs...)
}

func GetRequestCallback(state state.State, bhash types.Hash, uint320 uint32) (ret types1.RuntimeCall, isSome bool, err error) {
	key, err := MakeRequestCallbackStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetRequestCallbackLatest(state state.State, uint320 uint32) (ret types1.RuntimeCall, isSome bool, err error) {
	key, err := MakeRequestCallbackStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for Signature
//
//	State of the threshold signature requested.
func MakeSignatureStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotThresholdSigner", "Signature", byteArgs...)
}

var SignatureResultDefaultBytes, _ = hex.DecodeString("02")

func GetSignature(state state.State, bhash types.Hash, uint320 uint32) (ret types1.AsyncResult1, err error) {
	key, err := MakeSignatureStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SignatureResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetSignatureLatest(state state.State, uint320 uint32) (ret types1.AsyncResult1, err error) {
	key, err := MakeSignatureStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SignatureResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CeremonyRetryQueues
//
//	A map containing lists of ceremony ids that should be retried at the block stored in the
//	key.
func MakeCeremonyRetryQueuesStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotThresholdSigner", "CeremonyRetryQueues", byteArgs...)
}

var CeremonyRetryQueuesResultDefaultBytes, _ = hex.DecodeString("00")

func GetCeremonyRetryQueues(state state.State, bhash types.Hash, uint320 uint32) (ret []uint64, err error) {
	key, err := MakeCeremonyRetryQueuesStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CeremonyRetryQueuesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCeremonyRetryQueuesLatest(state state.State, uint320 uint32) (ret []uint64, err error) {
	key, err := MakeCeremonyRetryQueuesStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CeremonyRetryQueuesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for RequestRetryQueue
func MakeRequestRetryQueueStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotThresholdSigner", "RequestRetryQueue", byteArgs...)
}

var RequestRetryQueueResultDefaultBytes, _ = hex.DecodeString("00")

func GetRequestRetryQueue(state state.State, bhash types.Hash, uint320 uint32) (ret []uint32, err error) {
	key, err := MakeRequestRetryQueueStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(RequestRetryQueueResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetRequestRetryQueueLatest(state state.State, uint320 uint32) (ret []uint32, err error) {
	key, err := MakeRequestRetryQueueStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(RequestRetryQueueResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for ThresholdSignatureResponseTimeout id={{false [4]}}
//
//	Maximum duration of a threshold signing ceremony before it is timed out and retried
func MakeThresholdSignatureResponseTimeoutStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotThresholdSigner", "ThresholdSignatureResponseTimeout")
}

var ThresholdSignatureResponseTimeoutResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetThresholdSignatureResponseTimeout(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeThresholdSignatureResponseTimeoutStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ThresholdSignatureResponseTimeoutResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetThresholdSignatureResponseTimeoutLatest(state state.State) (ret uint32, err error) {
	key, err := MakeThresholdSignatureResponseTimeoutStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ThresholdSignatureResponseTimeoutResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

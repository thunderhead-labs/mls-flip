package ethereumbroadcaster

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for BroadcastIdCounter id={{false [4]}}
//
//	A counter for incrementing the broadcast id.
func MakeBroadcastIdCounterStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "EthereumBroadcaster", "BroadcastIdCounter")
}

var BroadcastIdCounterResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetBroadcastIdCounter(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeBroadcastIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BroadcastIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBroadcastIdCounterLatest(state state.State) (ret uint32, err error) {
	key, err := MakeBroadcastIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BroadcastIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for RequestCallbacks
//
//	Callbacks to be dispatched when the SignatureAccepted event has been witnessed.
func MakeRequestCallbacksStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumBroadcaster", "RequestCallbacks", byteArgs...)
}

func GetRequestCallbacks(state state.State, bhash types.Hash, uint320 uint32) (ret types1.RuntimeCall, isSome bool, err error) {
	key, err := MakeRequestCallbacksStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetRequestCallbacksLatest(state state.State, uint320 uint32) (ret types1.RuntimeCall, isSome bool, err error) {
	key, err := MakeRequestCallbacksStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for RotationBroadcast
func MakeRotationBroadcastStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumBroadcaster", "RotationBroadcast", byteArgs...)
}

var RotationBroadcastResultDefaultBytes, _ = hex.DecodeString("00")

func GetRotationBroadcast(state state.State, bhash types.Hash, uint320 uint32) (ret bool, err error) {
	key, err := MakeRotationBroadcastStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(RotationBroadcastResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetRotationBroadcastLatest(state state.State, uint320 uint32) (ret bool, err error) {
	key, err := MakeRotationBroadcastStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(RotationBroadcastResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for BroadcastAttemptCount
//
//	The last attempt number for a particular broadcast.
func MakeBroadcastAttemptCountStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumBroadcaster", "BroadcastAttemptCount", byteArgs...)
}

var BroadcastAttemptCountResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetBroadcastAttemptCount(state state.State, bhash types.Hash, uint320 uint32) (ret uint32, err error) {
	key, err := MakeBroadcastAttemptCountStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BroadcastAttemptCountResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBroadcastAttemptCountLatest(state state.State, uint320 uint32) (ret uint32, err error) {
	key, err := MakeBroadcastAttemptCountStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BroadcastAttemptCountResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for FailedBroadcasters
//
//	Contains a list of the authorities that have failed to sign a particular broadcast.
func MakeFailedBroadcastersStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumBroadcaster", "FailedBroadcasters", byteArgs...)
}

func GetFailedBroadcasters(state state.State, bhash types.Hash, uint320 uint32) (ret [][32]byte, isSome bool, err error) {
	key, err := MakeFailedBroadcastersStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetFailedBroadcastersLatest(state state.State, uint320 uint32) (ret [][32]byte, isSome bool, err error) {
	key, err := MakeFailedBroadcastersStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for AwaitingBroadcast
//
//	Live transaction broadcast requests.
func MakeAwaitingBroadcastStorageKey(broadcastAttemptId0 types1.BroadcastAttemptId) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(broadcastAttemptId0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumBroadcaster", "AwaitingBroadcast", byteArgs...)
}

func GetAwaitingBroadcast(state state.State, bhash types.Hash, broadcastAttemptId0 types1.BroadcastAttemptId) (ret types1.TransactionSigningAttempt, isSome bool, err error) {
	key, err := MakeAwaitingBroadcastStorageKey(broadcastAttemptId0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetAwaitingBroadcastLatest(state state.State, broadcastAttemptId0 types1.BroadcastAttemptId) (ret types1.TransactionSigningAttempt, isSome bool, err error) {
	key, err := MakeAwaitingBroadcastStorageKey(broadcastAttemptId0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for TransactionOutIdToBroadcastId
//
//	Lookup table between TransactionOutId -> Broadcast.
func MakeTransactionOutIdToBroadcastIdStorageKey(schnorrVerificationComponents0 types1.SchnorrVerificationComponents) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(schnorrVerificationComponents0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumBroadcaster", "TransactionOutIdToBroadcastId", byteArgs...)
}

func GetTransactionOutIdToBroadcastId(state state.State, bhash types.Hash, schnorrVerificationComponents0 types1.SchnorrVerificationComponents) (ret uint32, isSome bool, err error) {
	key, err := MakeTransactionOutIdToBroadcastIdStorageKey(schnorrVerificationComponents0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetTransactionOutIdToBroadcastIdLatest(state state.State, schnorrVerificationComponents0 types1.SchnorrVerificationComponents) (ret uint32, isSome bool, err error) {
	key, err := MakeTransactionOutIdToBroadcastIdStorageKey(schnorrVerificationComponents0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for BroadcastRetryQueue id={{false [394]}}
//
//	The list of failed broadcasts pending retry.
func MakeBroadcastRetryQueueStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "EthereumBroadcaster", "BroadcastRetryQueue")
}

var BroadcastRetryQueueResultDefaultBytes, _ = hex.DecodeString("00")

func GetBroadcastRetryQueue(state state.State, bhash types.Hash) (ret []types1.BroadcastAttempt, err error) {
	key, err := MakeBroadcastRetryQueueStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BroadcastRetryQueueResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBroadcastRetryQueueLatest(state state.State) (ret []types1.BroadcastAttempt, err error) {
	key, err := MakeBroadcastRetryQueueStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BroadcastRetryQueueResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for Timeouts
//
//	A mapping from block number to a list of signing or broadcast attempts that expire at that
//	block number.
func MakeTimeoutsStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumBroadcaster", "Timeouts", byteArgs...)
}

var TimeoutsResultDefaultBytes, _ = hex.DecodeString("00")

func GetTimeouts(state state.State, bhash types.Hash, uint320 uint32) (ret []types1.BroadcastAttemptId, err error) {
	key, err := MakeTimeoutsStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(TimeoutsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetTimeoutsLatest(state state.State, uint320 uint32) (ret []types1.BroadcastAttemptId, err error) {
	key, err := MakeTimeoutsStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(TimeoutsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for ThresholdSignatureData
//
//	Stores all needed information to be able to re-request the signature
func MakeThresholdSignatureDataStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumBroadcaster", "ThresholdSignatureData", byteArgs...)
}

func GetThresholdSignatureData(state state.State, bhash types.Hash, uint320 uint32) (ret types1.TupleOfEthereumApiSchnorrVerificationComponents, isSome bool, err error) {
	key, err := MakeThresholdSignatureDataStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetThresholdSignatureDataLatest(state state.State, uint320 uint32) (ret types1.TupleOfEthereumApiSchnorrVerificationComponents, isSome bool, err error) {
	key, err := MakeThresholdSignatureDataStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for TransactionFeeDeficit
//
//	Tracks how much a signer id is owed for paying transaction fees.
func MakeTransactionFeeDeficitStorageKey(byteArray200 [20]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray200)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "EthereumBroadcaster", "TransactionFeeDeficit", byteArgs...)
}

var TransactionFeeDeficitResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetTransactionFeeDeficit(state state.State, bhash types.Hash, byteArray200 [20]byte) (ret types.U128, err error) {
	key, err := MakeTransactionFeeDeficitStorageKey(byteArray200)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(TransactionFeeDeficitResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetTransactionFeeDeficitLatest(state state.State, byteArray200 [20]byte) (ret types.U128, err error) {
	key, err := MakeTransactionFeeDeficitStorageKey(byteArray200)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(TransactionFeeDeficitResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

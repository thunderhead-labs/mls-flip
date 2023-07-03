package funding

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for ActiveBidder
//
//	Store the list of funded accounts and whether or not they are a active bidder.
func MakeActiveBidderStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Funding", "ActiveBidder", byteArgs...)
}

var ActiveBidderResultDefaultBytes, _ = hex.DecodeString("00")

func GetActiveBidder(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret bool, err error) {
	key, err := MakeActiveBidderStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ActiveBidderResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetActiveBidderLatest(state state.State, byteArray320 [32]byte) (ret bool, err error) {
	key, err := MakeActiveBidderStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ActiveBidderResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for PendingRedemptions
//
//	PendingRedemptions stores a () for the account until the redemption is executed or the
//	redemption expires.
func MakePendingRedemptionsStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Funding", "PendingRedemptions", byteArgs...)
}

func GetPendingRedemptions(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret struct{}, isSome bool, err error) {
	key, err := MakePendingRedemptionsStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetPendingRedemptionsLatest(state state.State, byteArray320 [32]byte) (ret struct{}, isSome bool, err error) {
	key, err := MakePendingRedemptionsStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for WithdrawalAddresses
//
//	Locks a particular account's ability to redeem to a particular ETH address.
func MakeWithdrawalAddressesStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Funding", "WithdrawalAddresses", byteArgs...)
}

func GetWithdrawalAddresses(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret [20]byte, isSome bool, err error) {
	key, err := MakeWithdrawalAddressesStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetWithdrawalAddressesLatest(state state.State, byteArray320 [32]byte) (ret [20]byte, isSome bool, err error) {
	key, err := MakeWithdrawalAddressesStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for FailedFundingAttempts
//
//	Currently just used to record failed funding attempts so that if necessary in the future we
//	can use it to recover user funds.
func MakeFailedFundingAttemptsStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Funding", "FailedFundingAttempts", byteArgs...)
}

var FailedFundingAttemptsResultDefaultBytes, _ = hex.DecodeString("00")

func GetFailedFundingAttempts(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret []types1.TupleOfByteArray20U128, err error) {
	key, err := MakeFailedFundingAttemptsStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(FailedFundingAttemptsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetFailedFundingAttemptsLatest(state state.State, byteArray320 [32]byte) (ret []types1.TupleOfByteArray20U128, err error) {
	key, err := MakeFailedFundingAttemptsStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(FailedFundingAttemptsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for MinimumFunding id={{false [38]}}
//
//	The minimum amount a user can fund their account with, and therefore the minimum balance
//	they must have remaining after they redeem.
func MakeMinimumFundingStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Funding", "MinimumFunding")
}

var MinimumFundingResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetMinimumFunding(state state.State, bhash types.Hash) (ret types.U128, err error) {
	key, err := MakeMinimumFundingStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(MinimumFundingResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetMinimumFundingLatest(state state.State) (ret types.U128, err error) {
	key, err := MakeMinimumFundingStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(MinimumFundingResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for RedemptionTTLSeconds id={{false [9]}}
//
//	TTL for a redemption from the moment of issue.
func MakeRedemptionTTLSecondsStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Funding", "RedemptionTTLSeconds")
}

var RedemptionTTLSecondsResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetRedemptionTTLSeconds(state state.State, bhash types.Hash) (ret uint64, err error) {
	key, err := MakeRedemptionTTLSecondsStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(RedemptionTTLSecondsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetRedemptionTTLSecondsLatest(state state.State) (ret uint64, err error) {
	key, err := MakeRedemptionTTLSecondsStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(RedemptionTTLSecondsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for RedemptionTax id={{false [38]}}
//
//	The fee levied for every redemption request. Can be updated by Governance.
func MakeRedemptionTaxStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Funding", "RedemptionTax")
}

var RedemptionTaxResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetRedemptionTax(state state.State, bhash types.Hash) (ret types.U128, err error) {
	key, err := MakeRedemptionTaxStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(RedemptionTaxResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetRedemptionTaxLatest(state state.State) (ret types.U128, err error) {
	key, err := MakeRedemptionTaxStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(RedemptionTaxResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

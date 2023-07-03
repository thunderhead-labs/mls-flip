package flip

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for Account
//
//	Funds belonging to on-chain accounts.
func MakeAccountStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Flip", "Account", byteArgs...)
}

var AccountResultDefaultBytes, _ = hex.DecodeString("0000000000000000000000000000000000000000000000000000000000000000")

func GetAccount(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret types1.FlipAccount, err error) {
	key, err := MakeAccountStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(AccountResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetAccountLatest(state state.State, byteArray320 [32]byte) (ret types1.FlipAccount, err error) {
	key, err := MakeAccountStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(AccountResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for Reserve
//
//	Funds belonging to on-chain reserves.
func MakeReserveStorageKey(byteArray40 [4]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray40)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Flip", "Reserve", byteArgs...)
}

var ReserveResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetReserve(state state.State, bhash types.Hash, byteArray40 [4]byte) (ret types.U128, err error) {
	key, err := MakeReserveStorageKey(byteArray40)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ReserveResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetReserveLatest(state state.State, byteArray40 [4]byte) (ret types.U128, err error) {
	key, err := MakeReserveStorageKey(byteArray40)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ReserveResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for PendingRedemptionsReserve
func MakePendingRedemptionsReserveStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Flip", "PendingRedemptionsReserve", byteArgs...)
}

func GetPendingRedemptionsReserve(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret types.U128, isSome bool, err error) {
	key, err := MakePendingRedemptionsReserveStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetPendingRedemptionsReserveLatest(state state.State, byteArray320 [32]byte) (ret types.U128, isSome bool, err error) {
	key, err := MakePendingRedemptionsReserveStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for TotalIssuance id={{false [38]}}
//
//	The total number of tokens issued.
func MakeTotalIssuanceStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Flip", "TotalIssuance")
}

var TotalIssuanceResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetTotalIssuance(state state.State, bhash types.Hash) (ret types.U128, err error) {
	key, err := MakeTotalIssuanceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(TotalIssuanceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetTotalIssuanceLatest(state state.State) (ret types.U128, err error) {
	key, err := MakeTotalIssuanceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(TotalIssuanceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for SlashingRate id={{false [39]}}
//
//	The per-block slashing rate expressed as a proportion of a validator's bond.
func MakeSlashingRateStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Flip", "SlashingRate")
}

var SlashingRateResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetSlashingRate(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeSlashingRateStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SlashingRateResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetSlashingRateLatest(state state.State) (ret uint32, err error) {
	key, err := MakeSlashingRateStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SlashingRateResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for OffchainFunds id={{false [38]}}
//
//	The number of tokens currently off-chain.
func MakeOffchainFundsStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Flip", "OffchainFunds")
}

var OffchainFundsResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetOffchainFunds(state state.State, bhash types.Hash) (ret types.U128, err error) {
	key, err := MakeOffchainFundsStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(OffchainFundsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetOffchainFundsLatest(state state.State) (ret types.U128, err error) {
	key, err := MakeOffchainFundsStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(OffchainFundsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

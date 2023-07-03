package emissions

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for LastSupplyUpdateBlock id={{false [4]}}
//
//	The block number at which we last updated supply to the Eth Chain.
func MakeLastSupplyUpdateBlockStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Emissions", "LastSupplyUpdateBlock")
}

var LastSupplyUpdateBlockResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetLastSupplyUpdateBlock(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeLastSupplyUpdateBlockStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(LastSupplyUpdateBlockResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetLastSupplyUpdateBlockLatest(state state.State) (ret uint32, err error) {
	key, err := MakeLastSupplyUpdateBlockStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(LastSupplyUpdateBlockResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CurrentAuthorityEmissionPerBlock id={{false [38]}}
//
//	The amount of Flip we mint to validators per block.
func MakeCurrentAuthorityEmissionPerBlockStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Emissions", "CurrentAuthorityEmissionPerBlock")
}

var CurrentAuthorityEmissionPerBlockResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetCurrentAuthorityEmissionPerBlock(state state.State, bhash types.Hash) (ret types.U128, err error) {
	key, err := MakeCurrentAuthorityEmissionPerBlockStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentAuthorityEmissionPerBlockResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCurrentAuthorityEmissionPerBlockLatest(state state.State) (ret types.U128, err error) {
	key, err := MakeCurrentAuthorityEmissionPerBlockStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentAuthorityEmissionPerBlockResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for BackupNodeEmissionPerBlock id={{false [38]}}
//
//	The amount of Flip we mint to backup nodes per block.
func MakeBackupNodeEmissionPerBlockStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Emissions", "BackupNodeEmissionPerBlock")
}

var BackupNodeEmissionPerBlockResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetBackupNodeEmissionPerBlock(state state.State, bhash types.Hash) (ret types.U128, err error) {
	key, err := MakeBackupNodeEmissionPerBlockStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BackupNodeEmissionPerBlockResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBackupNodeEmissionPerBlockLatest(state state.State) (ret types.U128, err error) {
	key, err := MakeBackupNodeEmissionPerBlockStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BackupNodeEmissionPerBlockResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CurrentAuthorityEmissionInflation id={{false [4]}}
//
//	Annual inflation set aside for current authorities, expressed as basis points ie. hundredths
//	of a percent.
func MakeCurrentAuthorityEmissionInflationStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Emissions", "CurrentAuthorityEmissionInflation")
}

var CurrentAuthorityEmissionInflationResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetCurrentAuthorityEmissionInflation(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeCurrentAuthorityEmissionInflationStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentAuthorityEmissionInflationResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCurrentAuthorityEmissionInflationLatest(state state.State) (ret uint32, err error) {
	key, err := MakeCurrentAuthorityEmissionInflationStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentAuthorityEmissionInflationResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for BackupNodeEmissionInflation id={{false [4]}}
//
//	Annual inflation set aside for *backup* nodes, expressed as basis points ie. hundredths
//	of a percent.
func MakeBackupNodeEmissionInflationStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Emissions", "BackupNodeEmissionInflation")
}

var BackupNodeEmissionInflationResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetBackupNodeEmissionInflation(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeBackupNodeEmissionInflationStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BackupNodeEmissionInflationResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBackupNodeEmissionInflationLatest(state state.State) (ret uint32, err error) {
	key, err := MakeBackupNodeEmissionInflationStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BackupNodeEmissionInflationResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for SupplyUpdateInterval id={{false [4]}}
//
//	Mint interval in blocks
func MakeSupplyUpdateIntervalStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Emissions", "SupplyUpdateInterval")
}

var SupplyUpdateIntervalResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetSupplyUpdateInterval(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeSupplyUpdateIntervalStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SupplyUpdateIntervalResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetSupplyUpdateIntervalLatest(state state.State) (ret uint32, err error) {
	key, err := MakeSupplyUpdateIntervalStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(SupplyUpdateIntervalResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

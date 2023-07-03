package polkadotvault

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for Vaults
//
//	A map of vaults by epoch.
func MakeVaultsStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "Vaults", byteArgs...)
}

func GetVaults(state state.State, bhash types.Hash, uint320 uint32) (ret types1.Vault1, isSome bool, err error) {
	key, err := MakeVaultsStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetVaultsLatest(state state.State, uint320 uint32) (ret types1.Vault1, isSome bool, err error) {
	key, err := MakeVaultsStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for CurrentVaultEpochAndState id={{false [341]}}
//
//	The epoch whose authorities control the current vault key.
func MakeCurrentVaultEpochAndStateStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "CurrentVaultEpochAndState")
}

func GetCurrentVaultEpochAndState(state state.State, bhash types.Hash) (ret types1.VaultEpochAndState, isSome bool, err error) {
	key, err := MakeCurrentVaultEpochAndStateStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetCurrentVaultEpochAndStateLatest(state state.State) (ret types1.VaultEpochAndState, isSome bool, err error) {
	key, err := MakeCurrentVaultEpochAndStateStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for PendingVaultRotation id={{false [354]}}
//
//	Vault rotation statuses for the current epoch rotation.
func MakePendingVaultRotationStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "PendingVaultRotation")
}

func GetPendingVaultRotation(state state.State, bhash types.Hash) (ret types1.VaultRotationStatus1, isSome bool, err error) {
	key, err := MakePendingVaultRotationStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetPendingVaultRotationLatest(state state.State) (ret types1.VaultRotationStatus1, isSome bool, err error) {
	key, err := MakePendingVaultRotationStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for KeygenSuccessVoters
//
//	The voters who voted for success for a particular agg key rotation
func MakeKeygenSuccessVotersStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "KeygenSuccessVoters", byteArgs...)
}

var KeygenSuccessVotersResultDefaultBytes, _ = hex.DecodeString("00")

func GetKeygenSuccessVoters(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret [][32]byte, err error) {
	key, err := MakeKeygenSuccessVotersStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeygenSuccessVotersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetKeygenSuccessVotersLatest(state state.State, byteArray320 [32]byte) (ret [][32]byte, err error) {
	key, err := MakeKeygenSuccessVotersStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeygenSuccessVotersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for KeygenFailureVoters id={{false [50]}}
//
//	The voters who voted for failure for a particular agg key rotation
func MakeKeygenFailureVotersStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "KeygenFailureVoters")
}

var KeygenFailureVotersResultDefaultBytes, _ = hex.DecodeString("00")

func GetKeygenFailureVoters(state state.State, bhash types.Hash) (ret [][32]byte, err error) {
	key, err := MakeKeygenFailureVotersStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeygenFailureVotersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetKeygenFailureVotersLatest(state state.State) (ret [][32]byte, err error) {
	key, err := MakeKeygenFailureVotersStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeygenFailureVotersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for KeyHandoverSuccessVoters
//
//	The voters who voted for success for a particular key handover ceremony
func MakeKeyHandoverSuccessVotersStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "KeyHandoverSuccessVoters", byteArgs...)
}

var KeyHandoverSuccessVotersResultDefaultBytes, _ = hex.DecodeString("00")

func GetKeyHandoverSuccessVoters(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret [][32]byte, err error) {
	key, err := MakeKeyHandoverSuccessVotersStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeyHandoverSuccessVotersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetKeyHandoverSuccessVotersLatest(state state.State, byteArray320 [32]byte) (ret [][32]byte, err error) {
	key, err := MakeKeyHandoverSuccessVotersStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeyHandoverSuccessVotersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for KeyHandoverFailureVoters id={{false [50]}}
//
//	The voters who voted for failure for a particular key handover ceremony
func MakeKeyHandoverFailureVotersStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "KeyHandoverFailureVoters")
}

var KeyHandoverFailureVotersResultDefaultBytes, _ = hex.DecodeString("00")

func GetKeyHandoverFailureVoters(state state.State, bhash types.Hash) (ret [][32]byte, err error) {
	key, err := MakeKeyHandoverFailureVotersStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeyHandoverFailureVotersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetKeyHandoverFailureVotersLatest(state state.State) (ret [][32]byte, err error) {
	key, err := MakeKeyHandoverFailureVotersStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeyHandoverFailureVotersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for KeygenResolutionPendingSince id={{false [4]}}
//
//	The block since which we have been waiting for keygen to be resolved.
func MakeKeygenResolutionPendingSinceStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "KeygenResolutionPendingSince")
}

var KeygenResolutionPendingSinceResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetKeygenResolutionPendingSince(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeKeygenResolutionPendingSinceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeygenResolutionPendingSinceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetKeygenResolutionPendingSinceLatest(state state.State) (ret uint32, err error) {
	key, err := MakeKeygenResolutionPendingSinceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeygenResolutionPendingSinceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for KeyHandoverResolutionPendingSince id={{false [4]}}
//
//	The block since which we have been waiting for key handover to be resolved.
func MakeKeyHandoverResolutionPendingSinceStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "KeyHandoverResolutionPendingSince")
}

var KeyHandoverResolutionPendingSinceResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetKeyHandoverResolutionPendingSince(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeKeyHandoverResolutionPendingSinceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeyHandoverResolutionPendingSinceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetKeyHandoverResolutionPendingSinceLatest(state state.State) (ret uint32, err error) {
	key, err := MakeKeyHandoverResolutionPendingSinceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeyHandoverResolutionPendingSinceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for KeygenResponseTimeout id={{false [4]}}
func MakeKeygenResponseTimeoutStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "KeygenResponseTimeout")
}

var KeygenResponseTimeoutResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetKeygenResponseTimeout(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeKeygenResponseTimeoutStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeygenResponseTimeoutResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetKeygenResponseTimeoutLatest(state state.State) (ret uint32, err error) {
	key, err := MakeKeygenResponseTimeoutStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeygenResponseTimeoutResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for KeygenSlashRate id={{false [211]}}
//
//	The % amoount of the bond that is slashed for an agreed reported party
//	(2/3 must agree the node was an offender) on keygen failure.
func MakeKeygenSlashRateStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "KeygenSlashRate")
}

var KeygenSlashRateResultDefaultBytes, _ = hex.DecodeString("00")

func GetKeygenSlashRate(state state.State, bhash types.Hash) (ret byte, err error) {
	key, err := MakeKeygenSlashRateStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeygenSlashRateResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetKeygenSlashRateLatest(state state.State) (ret byte, err error) {
	key, err := MakeKeygenSlashRateStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(KeygenSlashRateResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CeremonyIdCounter id={{false [9]}}
//
//	Counter for generating unique ceremony ids.
func MakeCeremonyIdCounterStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "PolkadotVault", "CeremonyIdCounter")
}

var CeremonyIdCounterResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetCeremonyIdCounter(state state.State, bhash types.Hash) (ret uint64, err error) {
	key, err := MakeCeremonyIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CeremonyIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCeremonyIdCounterLatest(state state.State) (ret uint64, err error) {
	key, err := MakeCeremonyIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CeremonyIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

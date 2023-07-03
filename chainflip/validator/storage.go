package validator

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for RedemptionPeriodAsPercentage id={{false [2]}}
//
//	Percentage of epoch we allow redemptions.
func MakeRedemptionPeriodAsPercentageStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "RedemptionPeriodAsPercentage")
}

var RedemptionPeriodAsPercentageResultDefaultBytes, _ = hex.DecodeString("00")

func GetRedemptionPeriodAsPercentage(state state.State, bhash types.Hash) (ret byte, err error) {
	key, err := MakeRedemptionPeriodAsPercentageStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(RedemptionPeriodAsPercentageResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetRedemptionPeriodAsPercentageLatest(state state.State) (ret byte, err error) {
	key, err := MakeRedemptionPeriodAsPercentageStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(RedemptionPeriodAsPercentageResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CurrentEpochStartedAt id={{false [4]}}
//
//	The starting block number for the current epoch.
func MakeCurrentEpochStartedAtStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "CurrentEpochStartedAt")
}

var CurrentEpochStartedAtResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetCurrentEpochStartedAt(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeCurrentEpochStartedAtStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentEpochStartedAtResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCurrentEpochStartedAtLatest(state state.State) (ret uint32, err error) {
	key, err := MakeCurrentEpochStartedAtStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentEpochStartedAtResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for BlocksPerEpoch id={{false [4]}}
//
//	The duration of an epoch in blocks.
func MakeBlocksPerEpochStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "BlocksPerEpoch")
}

var BlocksPerEpochResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetBlocksPerEpoch(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeBlocksPerEpochStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BlocksPerEpochResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBlocksPerEpochLatest(state state.State) (ret uint32, err error) {
	key, err := MakeBlocksPerEpochStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BlocksPerEpochResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CurrentEpoch id={{false [4]}}
//
//	Current epoch index.
func MakeCurrentEpochStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "CurrentEpoch")
}

var CurrentEpochResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetCurrentEpoch(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeCurrentEpochStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentEpochResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCurrentEpochLatest(state state.State) (ret uint32, err error) {
	key, err := MakeCurrentEpochStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentEpochResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for AuthorityIndex
//
//	Defines a unique index for each authority for each epoch.
func MakeAuthorityIndexStorageKey(tupleOfUint32ByteArray3220 uint32, tupleOfUint32ByteArray3221 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(tupleOfUint32ByteArray3220)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	encBytes, err = codec.Encode(tupleOfUint32ByteArray3221)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Validator", "AuthorityIndex", byteArgs...)
}

func GetAuthorityIndex(state state.State, bhash types.Hash, tupleOfUint32ByteArray3220 uint32, tupleOfUint32ByteArray3221 [32]byte) (ret uint32, isSome bool, err error) {
	key, err := MakeAuthorityIndexStorageKey(tupleOfUint32ByteArray3220, tupleOfUint32ByteArray3221)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetAuthorityIndexLatest(state state.State, tupleOfUint32ByteArray3220 uint32, tupleOfUint32ByteArray3221 [32]byte) (ret uint32, isSome bool, err error) {
	key, err := MakeAuthorityIndexStorageKey(tupleOfUint32ByteArray3220, tupleOfUint32ByteArray3221)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for CurrentRotationPhase id={{false [48]}}
//
//	The rotation phase we are currently at.
func MakeCurrentRotationPhaseStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "CurrentRotationPhase")
}

var CurrentRotationPhaseResultDefaultBytes, _ = hex.DecodeString("00")

func GetCurrentRotationPhase(state state.State, bhash types.Hash) (ret types1.RotationPhase, err error) {
	key, err := MakeCurrentRotationPhaseStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentRotationPhaseResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCurrentRotationPhaseLatest(state state.State) (ret types1.RotationPhase, err error) {
	key, err := MakeCurrentRotationPhaseStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentRotationPhaseResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CurrentAuthorities id={{false [51]}}
//
//	A set of the current authorites.
func MakeCurrentAuthoritiesStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "CurrentAuthorities")
}

var CurrentAuthoritiesResultDefaultBytes, _ = hex.DecodeString("00")

func GetCurrentAuthorities(state state.State, bhash types.Hash) (ret [][32]byte, err error) {
	key, err := MakeCurrentAuthoritiesStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentAuthoritiesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCurrentAuthoritiesLatest(state state.State) (ret [][32]byte, err error) {
	key, err := MakeCurrentAuthoritiesStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentAuthoritiesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for VanityNames id={{false [297]}}
//
//	Vanity names of the validators stored as a Map with the current validator IDs as key.
func MakeVanityNamesStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "VanityNames")
}

var VanityNamesResultDefaultBytes, _ = hex.DecodeString("00")

func GetVanityNames(state state.State, bhash types.Hash) (ret []types1.TupleOfByteArray32ByteSlice, err error) {
	key, err := MakeVanityNamesStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(VanityNamesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetVanityNamesLatest(state state.State) (ret []types1.TupleOfByteArray32ByteSlice, err error) {
	key, err := MakeVanityNamesStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(VanityNamesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for Bond id={{false [38]}}
//
//	The bond of the current epoch.
func MakeBondStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "Bond")
}

var BondResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetBond(state state.State, bhash types.Hash) (ret types.U128, err error) {
	key, err := MakeBondStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BondResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBondLatest(state state.State) (ret types.U128, err error) {
	key, err := MakeBondStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BondResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for AccountPeerMapping
//
//	Account to Peer Mapping.
func MakeAccountPeerMappingStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Validator", "AccountPeerMapping", byteArgs...)
}

func GetAccountPeerMapping(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret types1.Tuple300, isSome bool, err error) {
	key, err := MakeAccountPeerMappingStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetAccountPeerMappingLatest(state state.State, byteArray320 [32]byte) (ret types1.Tuple300, isSome bool, err error) {
	key, err := MakeAccountPeerMappingStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for MappedPeers
//
//	Peers that are associated with account ids.
func MakeMappedPeersStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Validator", "MappedPeers", byteArgs...)
}

func GetMappedPeers(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret struct{}, isSome bool, err error) {
	key, err := MakeMappedPeersStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetMappedPeersLatest(state state.State, byteArray320 [32]byte) (ret struct{}, isSome bool, err error) {
	key, err := MakeMappedPeersStorageKey(byteArray320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for NodeCFEVersion
//
//	Node CFE version.
func MakeNodeCFEVersionStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Validator", "NodeCFEVersion", byteArgs...)
}

var NodeCFEVersionResultDefaultBytes, _ = hex.DecodeString("000000")

func GetNodeCFEVersion(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret types1.SemVer, err error) {
	key, err := MakeNodeCFEVersionStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(NodeCFEVersionResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetNodeCFEVersionLatest(state state.State, byteArray320 [32]byte) (ret types1.SemVer, err error) {
	key, err := MakeNodeCFEVersionStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(NodeCFEVersionResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for LastExpiredEpoch id={{false [4]}}
//
//	The last expired epoch index.
func MakeLastExpiredEpochStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "LastExpiredEpoch")
}

var LastExpiredEpochResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetLastExpiredEpoch(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeLastExpiredEpochStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(LastExpiredEpochResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetLastExpiredEpochLatest(state state.State) (ret uint32, err error) {
	key, err := MakeLastExpiredEpochStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(LastExpiredEpochResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for EpochExpiries
//
//	A map storing the expiry block numbers for old epochs.
func MakeEpochExpiriesStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Validator", "EpochExpiries", byteArgs...)
}

func GetEpochExpiries(state state.State, bhash types.Hash, uint320 uint32) (ret uint32, isSome bool, err error) {
	key, err := MakeEpochExpiriesStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetEpochExpiriesLatest(state state.State, uint320 uint32) (ret uint32, isSome bool, err error) {
	key, err := MakeEpochExpiriesStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for HistoricalAuthorities
//
//	A map between an epoch and the set of authorities (participating in this epoch).
func MakeHistoricalAuthoritiesStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Validator", "HistoricalAuthorities", byteArgs...)
}

var HistoricalAuthoritiesResultDefaultBytes, _ = hex.DecodeString("00")

func GetHistoricalAuthorities(state state.State, bhash types.Hash, uint320 uint32) (ret [][32]byte, err error) {
	key, err := MakeHistoricalAuthoritiesStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(HistoricalAuthoritiesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetHistoricalAuthoritiesLatest(state state.State, uint320 uint32) (ret [][32]byte, err error) {
	key, err := MakeHistoricalAuthoritiesStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(HistoricalAuthoritiesResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for HistoricalBonds
//
//	A map between an epoch and the bonded balance (MAB)
func MakeHistoricalBondsStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Validator", "HistoricalBonds", byteArgs...)
}

var HistoricalBondsResultDefaultBytes, _ = hex.DecodeString("00000000000000000000000000000000")

func GetHistoricalBonds(state state.State, bhash types.Hash, uint320 uint32) (ret types.U128, err error) {
	key, err := MakeHistoricalBondsStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(HistoricalBondsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetHistoricalBondsLatest(state state.State, uint320 uint32) (ret types.U128, err error) {
	key, err := MakeHistoricalBondsStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(HistoricalBondsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for HistoricalActiveEpochs
//
//	A map between an authority and a set of all the active epochs a node was an authority in
func MakeHistoricalActiveEpochsStorageKey(byteArray320 [32]byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteArray320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Validator", "HistoricalActiveEpochs", byteArgs...)
}

var HistoricalActiveEpochsResultDefaultBytes, _ = hex.DecodeString("00")

func GetHistoricalActiveEpochs(state state.State, bhash types.Hash, byteArray320 [32]byte) (ret []uint32, err error) {
	key, err := MakeHistoricalActiveEpochsStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(HistoricalActiveEpochsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetHistoricalActiveEpochsLatest(state state.State, byteArray320 [32]byte) (ret []uint32, err error) {
	key, err := MakeHistoricalActiveEpochsStorageKey(byteArray320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(HistoricalActiveEpochsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for Backups id={{false [301]}}
//
//	Backups, validator nodes who are not in the authority set.
func MakeBackupsStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "Backups")
}

var BackupsResultDefaultBytes, _ = hex.DecodeString("00")

func GetBackups(state state.State, bhash types.Hash) (ret []types1.TupleOfByteArray32U128, err error) {
	key, err := MakeBackupsStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BackupsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBackupsLatest(state state.State) (ret []types1.TupleOfByteArray32U128, err error) {
	key, err := MakeBackupsStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BackupsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for BackupRewardNodePercentage id={{false [2]}}
//
//	Determines the number of backup nodes who receive rewards as a percentage
//	of the authority count.
func MakeBackupRewardNodePercentageStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "BackupRewardNodePercentage")
}

var BackupRewardNodePercentageResultDefaultBytes, _ = hex.DecodeString("00")

func GetBackupRewardNodePercentage(state state.State, bhash types.Hash) (ret byte, err error) {
	key, err := MakeBackupRewardNodePercentageStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BackupRewardNodePercentageResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBackupRewardNodePercentageLatest(state state.State) (ret byte, err error) {
	key, err := MakeBackupRewardNodePercentageStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BackupRewardNodePercentageResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for AuthoritySetMinSize id={{false [4]}}
//
//	The absolute minimum number of authority nodes for the next epoch.
func MakeAuthoritySetMinSizeStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "AuthoritySetMinSize")
}

var AuthoritySetMinSizeResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetAuthoritySetMinSize(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeAuthoritySetMinSizeStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(AuthoritySetMinSizeResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetAuthoritySetMinSizeLatest(state state.State) (ret uint32, err error) {
	key, err := MakeAuthoritySetMinSizeStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(AuthoritySetMinSizeResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for AuctionParameters id={{false [55]}}
//
//	Auction parameters.
func MakeAuctionParametersStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Validator", "AuctionParameters")
}

var AuctionParametersResultDefaultBytes, _ = hex.DecodeString("000000000000000000000000")

func GetAuctionParameters(state state.State, bhash types.Hash) (ret types1.SetSizeParameters, err error) {
	key, err := MakeAuctionParametersStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(AuctionParametersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetAuctionParametersLatest(state state.State) (ret types1.SetSizeParameters, err error) {
	key, err := MakeAuctionParametersStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(AuctionParametersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

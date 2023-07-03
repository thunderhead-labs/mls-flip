package tokenholdergovernance

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for Proposals
//
//	All unresolved proposals that are open for backing, indexed by the block at which the vote
//	will be resolved.
func MakeProposalsStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "TokenholderGovernance", "Proposals", byteArgs...)
}

func GetProposals(state state.State, bhash types.Hash, uint320 uint32) (ret types1.Proposal, isSome bool, err error) {
	key, err := MakeProposalsStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetProposalsLatest(state state.State, uint320 uint32) (ret types1.Proposal, isSome bool, err error) {
	key, err := MakeProposalsStorageKey(uint320)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for Backers
//
//	The accounts currently backing each proposal.
func MakeBackersStorageKey(proposal0 types1.Proposal) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(proposal0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "TokenholderGovernance", "Backers", byteArgs...)
}

var BackersResultDefaultBytes, _ = hex.DecodeString("00")

func GetBackers(state state.State, bhash types.Hash, proposal0 types1.Proposal) (ret [][32]byte, err error) {
	key, err := MakeBackersStorageKey(proposal0)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BackersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBackersLatest(state state.State, proposal0 types1.Proposal) (ret [][32]byte, err error) {
	key, err := MakeBackersStorageKey(proposal0)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BackersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for GovKeyUpdateAwaitingEnactment id={{false [328]}}
//
//	The Government key proposal currently awaiting enactment, if any. Indexed by the block
//	number we will attempt to enact this update.
func MakeGovKeyUpdateAwaitingEnactmentStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "TokenholderGovernance", "GovKeyUpdateAwaitingEnactment")
}

func GetGovKeyUpdateAwaitingEnactment(state state.State, bhash types.Hash) (ret types1.TupleOfUint32TupleOfForeignChainByteSlice, isSome bool, err error) {
	key, err := MakeGovKeyUpdateAwaitingEnactmentStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetGovKeyUpdateAwaitingEnactmentLatest(state state.State) (ret types1.TupleOfUint32TupleOfForeignChainByteSlice, isSome bool, err error) {
	key, err := MakeGovKeyUpdateAwaitingEnactmentStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for CommKeyUpdateAwaitingEnactment id={{false [330]}}
//
//	The Community key proposal currently awaiting enactment, if any. Indexed by the block number
//	we will attempt to enact this update.
func MakeCommKeyUpdateAwaitingEnactmentStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "TokenholderGovernance", "CommKeyUpdateAwaitingEnactment")
}

func GetCommKeyUpdateAwaitingEnactment(state state.State, bhash types.Hash) (ret types1.TupleOfUint32ByteArray20, isSome bool, err error) {
	key, err := MakeCommKeyUpdateAwaitingEnactmentStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetCommKeyUpdateAwaitingEnactmentLatest(state state.State) (ret types1.TupleOfUint32ByteArray20, isSome bool, err error) {
	key, err := MakeCommKeyUpdateAwaitingEnactmentStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for GovKeys
//
//	Current Governance keys for foreign chains.
func MakeGovKeysStorageKey(foreignChain0 types1.ForeignChain) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(foreignChain0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "TokenholderGovernance", "GovKeys", byteArgs...)
}

func GetGovKeys(state state.State, bhash types.Hash, foreignChain0 types1.ForeignChain) (ret []byte, isSome bool, err error) {
	key, err := MakeGovKeysStorageKey(foreignChain0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetGovKeysLatest(state state.State, foreignChain0 types1.ForeignChain) (ret []byte, isSome bool, err error) {
	key, err := MakeGovKeysStorageKey(foreignChain0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

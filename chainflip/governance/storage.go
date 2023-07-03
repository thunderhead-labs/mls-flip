package governance

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for Proposals
//
//	Proposals.
func MakeProposalsStorageKey(uint320 uint32) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(uint320)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Governance", "Proposals", byteArgs...)
}

var ProposalsResultDefaultBytes, _ = hex.DecodeString("0000")

func GetProposals(state state.State, bhash types.Hash, uint320 uint32) (ret types1.Proposal1, err error) {
	key, err := MakeProposalsStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ProposalsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetProposalsLatest(state state.State, uint320 uint32) (ret types1.Proposal1, err error) {
	key, err := MakeProposalsStorageKey(uint320)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ProposalsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for ActiveProposals id={{false [323]}}
//
//	Active proposals.
func MakeActiveProposalsStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Governance", "ActiveProposals")
}

var ActiveProposalsResultDefaultBytes, _ = hex.DecodeString("00")

func GetActiveProposals(state state.State, bhash types.Hash) (ret []types1.ActiveProposal, err error) {
	key, err := MakeActiveProposalsStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ActiveProposalsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetActiveProposalsLatest(state state.State) (ret []types1.ActiveProposal, err error) {
	key, err := MakeActiveProposalsStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ActiveProposalsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for GovKeyWhitelistedCallHash id={{false [1]}}
//
//	Call hash that has been committed to by the Governance Key.
func MakeGovKeyWhitelistedCallHashStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Governance", "GovKeyWhitelistedCallHash")
}

func GetGovKeyWhitelistedCallHash(state state.State, bhash types.Hash) (ret [32]byte, isSome bool, err error) {
	key, err := MakeGovKeyWhitelistedCallHashStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetGovKeyWhitelistedCallHashLatest(state state.State) (ret [32]byte, isSome bool, err error) {
	key, err := MakeGovKeyWhitelistedCallHashStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for NextGovKeyCallHashNonce id={{false [4]}}
//
//	Any nonces before this have been consumed.
func MakeNextGovKeyCallHashNonceStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Governance", "NextGovKeyCallHashNonce")
}

var NextGovKeyCallHashNonceResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetNextGovKeyCallHashNonce(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeNextGovKeyCallHashNonceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(NextGovKeyCallHashNonceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetNextGovKeyCallHashNonceLatest(state state.State) (ret uint32, err error) {
	key, err := MakeNextGovKeyCallHashNonceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(NextGovKeyCallHashNonceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for ProposalIdCounter id={{false [4]}}
//
//	Number of proposals that have been submitted.
func MakeProposalIdCounterStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Governance", "ProposalIdCounter")
}

var ProposalIdCounterResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetProposalIdCounter(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakeProposalIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ProposalIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetProposalIdCounterLatest(state state.State) (ret uint32, err error) {
	key, err := MakeProposalIdCounterStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ProposalIdCounterResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for ExecutionPipeline id={{false [325]}}
//
//	Pipeline of proposals which will get executed in the next block.
func MakeExecutionPipelineStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Governance", "ExecutionPipeline")
}

var ExecutionPipelineResultDefaultBytes, _ = hex.DecodeString("00")

func GetExecutionPipeline(state state.State, bhash types.Hash) (ret []types1.TupleOfByteSliceUint32, err error) {
	key, err := MakeExecutionPipelineStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ExecutionPipelineResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetExecutionPipelineLatest(state state.State) (ret []types1.TupleOfByteSliceUint32, err error) {
	key, err := MakeExecutionPipelineStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ExecutionPipelineResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for ExpiryTime id={{false [9]}}
//
//	Time in seconds until a proposal expires.
func MakeExpiryTimeStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Governance", "ExpiryTime")
}

var ExpiryTimeResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetExpiryTime(state state.State, bhash types.Hash) (ret uint64, err error) {
	key, err := MakeExpiryTimeStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ExpiryTimeResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetExpiryTimeLatest(state state.State) (ret uint64, err error) {
	key, err := MakeExpiryTimeStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(ExpiryTimeResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for Members id={{false [51]}}
//
//	Accounts in the current governance set.
func MakeMembersStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Governance", "Members")
}

var MembersResultDefaultBytes, _ = hex.DecodeString("00")

func GetMembers(state state.State, bhash types.Hash) (ret [][32]byte, err error) {
	key, err := MakeMembersStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(MembersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetMembersLatest(state state.State) (ret [][32]byte, err error) {
	key, err := MakeMembersStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(MembersResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

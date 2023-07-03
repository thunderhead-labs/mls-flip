package environment

import (
	"encoding/hex"

	state "github.com/centrifuge/go-substrate-rpc-client/v4/rpc/state"
	types "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"
	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Make a storage key for CfeSettings id={{false [30]}}
//
//	The settings used by the CFE
func MakeCfeSettingsStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "CfeSettings")
}

var CfeSettingsResultDefaultBytes, _ = hex.DecodeString("06000000322c010000")

func GetCfeSettings(state state.State, bhash types.Hash) (ret types1.CfeSettings, err error) {
	key, err := MakeCfeSettingsStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CfeSettingsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCfeSettingsLatest(state state.State) (ret types1.CfeSettings, err error) {
	key, err := MakeCfeSettingsStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CfeSettingsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for CurrentSystemState id={{false [29]}}
//
//	The current state the system is in (normal, maintenance).
func MakeCurrentSystemStateStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "CurrentSystemState")
}

var CurrentSystemStateResultDefaultBytes, _ = hex.DecodeString("00")

func GetCurrentSystemState(state state.State, bhash types.Hash) (ret types1.SystemState, err error) {
	key, err := MakeCurrentSystemStateStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentSystemStateResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetCurrentSystemStateLatest(state state.State) (ret types1.SystemState, err error) {
	key, err := MakeCurrentSystemStateStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(CurrentSystemStateResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for EthereumSupportedAssets
//
//	Map of supported assets for ETH
func MakeEthereumSupportedAssetsStorageKey(asset0 types1.Asset) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(asset0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Environment", "EthereumSupportedAssets", byteArgs...)
}

func GetEthereumSupportedAssets(state state.State, bhash types.Hash, asset0 types1.Asset) (ret [20]byte, isSome bool, err error) {
	key, err := MakeEthereumSupportedAssetsStorageKey(asset0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetEthereumSupportedAssetsLatest(state state.State, asset0 types1.Asset) (ret [20]byte, isSome bool, err error) {
	key, err := MakeEthereumSupportedAssetsStorageKey(asset0)
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for EthereumStateChainGatewayAddress id={{false [32]}}
//
//	The address of the ETH state chain gatweay contract
func MakeEthereumStateChainGatewayAddressStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "EthereumStateChainGatewayAddress")
}

var EthereumStateChainGatewayAddressResultDefaultBytes, _ = hex.DecodeString("0000000000000000000000000000000000000000")

func GetEthereumStateChainGatewayAddress(state state.State, bhash types.Hash) (ret [20]byte, err error) {
	key, err := MakeEthereumStateChainGatewayAddressStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EthereumStateChainGatewayAddressResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetEthereumStateChainGatewayAddressLatest(state state.State) (ret [20]byte, err error) {
	key, err := MakeEthereumStateChainGatewayAddressStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EthereumStateChainGatewayAddressResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for EthereumKeyManagerAddress id={{false [32]}}
//
//	The address of the ETH key manager contract
func MakeEthereumKeyManagerAddressStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "EthereumKeyManagerAddress")
}

var EthereumKeyManagerAddressResultDefaultBytes, _ = hex.DecodeString("0000000000000000000000000000000000000000")

func GetEthereumKeyManagerAddress(state state.State, bhash types.Hash) (ret [20]byte, err error) {
	key, err := MakeEthereumKeyManagerAddressStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EthereumKeyManagerAddressResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetEthereumKeyManagerAddressLatest(state state.State) (ret [20]byte, err error) {
	key, err := MakeEthereumKeyManagerAddressStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EthereumKeyManagerAddressResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for EthereumVaultAddress id={{false [32]}}
//
//	The address of the ETH vault contract
func MakeEthereumVaultAddressStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "EthereumVaultAddress")
}

var EthereumVaultAddressResultDefaultBytes, _ = hex.DecodeString("0000000000000000000000000000000000000000")

func GetEthereumVaultAddress(state state.State, bhash types.Hash) (ret [20]byte, err error) {
	key, err := MakeEthereumVaultAddressStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EthereumVaultAddressResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetEthereumVaultAddressLatest(state state.State) (ret [20]byte, err error) {
	key, err := MakeEthereumVaultAddressStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EthereumVaultAddressResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for EthereumChainId id={{false [9]}}
//
//	The ETH chain id
func MakeEthereumChainIdStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "EthereumChainId")
}

var EthereumChainIdResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetEthereumChainId(state state.State, bhash types.Hash) (ret uint64, err error) {
	key, err := MakeEthereumChainIdStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EthereumChainIdResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetEthereumChainIdLatest(state state.State) (ret uint64, err error) {
	key, err := MakeEthereumChainIdStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EthereumChainIdResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for EthereumSignatureNonce id={{false [9]}}
func MakeEthereumSignatureNonceStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "EthereumSignatureNonce")
}

var EthereumSignatureNonceResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetEthereumSignatureNonce(state state.State, bhash types.Hash) (ret uint64, err error) {
	key, err := MakeEthereumSignatureNonceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EthereumSignatureNonceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetEthereumSignatureNonceLatest(state state.State) (ret uint64, err error) {
	key, err := MakeEthereumSignatureNonceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(EthereumSignatureNonceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for PolkadotGenesisHash id={{false [10]}}
func MakePolkadotGenesisHashStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "PolkadotGenesisHash")
}

var PolkadotGenesisHashResultDefaultBytes, _ = hex.DecodeString("0000000000000000000000000000000000000000000000000000000000000000")

func GetPolkadotGenesisHash(state state.State, bhash types.Hash) (ret [32]byte, err error) {
	key, err := MakePolkadotGenesisHashStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(PolkadotGenesisHashResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetPolkadotGenesisHashLatest(state state.State) (ret [32]byte, err error) {
	key, err := MakePolkadotGenesisHashStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(PolkadotGenesisHashResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for PolkadotVaultAccountId id={{false [33]}}
//
//	The Polkadot Vault Anonymous Account
func MakePolkadotVaultAccountIdStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "PolkadotVaultAccountId")
}

func GetPolkadotVaultAccountId(state state.State, bhash types.Hash) (ret [32]byte, isSome bool, err error) {
	key, err := MakePolkadotVaultAccountIdStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	return
}

func GetPolkadotVaultAccountIdLatest(state state.State) (ret [32]byte, isSome bool, err error) {
	key, err := MakePolkadotVaultAccountIdStorageKey()
	if err != nil {
		return
	}
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	return
}

// Make a storage key for PolkadotProxyAccountNonce id={{false [4]}}
//
//	Current Nonce of the current Polkadot Proxy Account
func MakePolkadotProxyAccountNonceStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "PolkadotProxyAccountNonce")
}

var PolkadotProxyAccountNonceResultDefaultBytes, _ = hex.DecodeString("00000000")

func GetPolkadotProxyAccountNonce(state state.State, bhash types.Hash) (ret uint32, err error) {
	key, err := MakePolkadotProxyAccountNonceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(PolkadotProxyAccountNonceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetPolkadotProxyAccountNonceLatest(state state.State) (ret uint32, err error) {
	key, err := MakePolkadotProxyAccountNonceStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(PolkadotProxyAccountNonceResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for PolkadotRuntimeVersion id={{false [34]}}
func MakePolkadotRuntimeVersionStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "PolkadotRuntimeVersion")
}

var PolkadotRuntimeVersionResultDefaultBytes, _ = hex.DecodeString("0000000000000000")

func GetPolkadotRuntimeVersion(state state.State, bhash types.Hash) (ret types1.RuntimeVersion, err error) {
	key, err := MakePolkadotRuntimeVersionStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(PolkadotRuntimeVersionResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetPolkadotRuntimeVersionLatest(state state.State) (ret types1.RuntimeVersion, err error) {
	key, err := MakePolkadotRuntimeVersionStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(PolkadotRuntimeVersionResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for BitcoinAvailableUtxos id={{false [158]}}
//
//	The set of available UTXOs available in our Bitcoin Vault.
func MakeBitcoinAvailableUtxosStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "BitcoinAvailableUtxos")
}

var BitcoinAvailableUtxosResultDefaultBytes, _ = hex.DecodeString("00")

func GetBitcoinAvailableUtxos(state state.State, bhash types.Hash) (ret []types1.Utxo, err error) {
	key, err := MakeBitcoinAvailableUtxosStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BitcoinAvailableUtxosResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBitcoinAvailableUtxosLatest(state state.State) (ret []types1.Utxo, err error) {
	key, err := MakeBitcoinAvailableUtxosStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BitcoinAvailableUtxosResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for BitcoinNetworkSelection id={{false [160]}}
//
//	Selection of the bitcoin network (mainnet, testnet or regtest) that the state chain
//	currently supports.
func MakeBitcoinNetworkSelectionStorageKey() (types.StorageKey, error) {
	return types.CreateStorageKey(&types1.Meta, "Environment", "BitcoinNetworkSelection")
}

var BitcoinNetworkSelectionResultDefaultBytes, _ = hex.DecodeString("00")

func GetBitcoinNetworkSelection(state state.State, bhash types.Hash) (ret types1.BitcoinNetwork, err error) {
	key, err := MakeBitcoinNetworkSelectionStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BitcoinNetworkSelectionResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBitcoinNetworkSelectionLatest(state state.State) (ret types1.BitcoinNetwork, err error) {
	key, err := MakeBitcoinNetworkSelectionStorageKey()
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BitcoinNetworkSelectionResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

// Make a storage key for BitcoinActiveDepositAddressDetails
//
//	Lookup for determining which salt and pubkey the current deposit Bitcoin Script was created
//	from.
func MakeBitcoinActiveDepositAddressDetailsStorageKey(byteSlice0 []byte) (types.StorageKey, error) {
	byteArgs := [][]byte{}
	encBytes := []byte{}
	var err error
	encBytes, err = codec.Encode(byteSlice0)
	if err != nil {
		return nil, err
	}
	byteArgs = append(byteArgs, encBytes)
	return types.CreateStorageKey(&types1.Meta, "Environment", "BitcoinActiveDepositAddressDetails", byteArgs...)
}

var BitcoinActiveDepositAddressDetailsResultDefaultBytes, _ = hex.DecodeString("000000000000000000000000000000000000000000000000000000000000000000000000")

func GetBitcoinActiveDepositAddressDetails(state state.State, bhash types.Hash, byteSlice0 []byte) (ret types1.TupleOfUint32ByteArray32, err error) {
	key, err := MakeBitcoinActiveDepositAddressDetailsStorageKey(byteSlice0)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorage(key, &ret, bhash)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BitcoinActiveDepositAddressDetailsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

func GetBitcoinActiveDepositAddressDetailsLatest(state state.State, byteSlice0 []byte) (ret types1.TupleOfUint32ByteArray32, err error) {
	key, err := MakeBitcoinActiveDepositAddressDetailsStorageKey(byteSlice0)
	if err != nil {
		return
	}
	var isSome bool
	isSome, err = state.GetStorageLatest(key, &ret)
	if err != nil {
		return
	}
	if !isSome {
		err = codec.Decode(BitcoinActiveDepositAddressDetailsResultDefaultBytes, &ret)
		if err != nil {
			return
		}
	}
	return
}

package liquidityprovider

import (
	types1 "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	types "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// For when the user wants to deposit assets into the Chain.
// Generates a new deposit address for the user to posit their assets.
func MakeRequestLiquidityDepositAddressCall(asset0 types.Asset1) types.RuntimeCall {
	return types.RuntimeCall{
		IsLiquidityProvider: true,
		AsLiquidityProviderField0: &types.PalletCfLpPalletCall{
			IsRequestLiquidityDepositAddress:       true,
			AsRequestLiquidityDepositAddressAsset0: &asset0,
		},
	}
}

// For when the user wants to withdraw their free balances out of the chain.
// Requires a valid foreign chain address.
func MakeWithdrawAssetCall(amount0 types1.U128, asset1 types.Asset1, destinationAddress2 types.EncodedAddress) types.RuntimeCall {
	return types.RuntimeCall{
		IsLiquidityProvider: true,
		AsLiquidityProviderField0: &types.PalletCfLpPalletCall{
			IsWithdrawAsset:                    true,
			AsWithdrawAssetAmount0:             amount0,
			AsWithdrawAssetAsset1:              asset1,
			AsWithdrawAssetDestinationAddress2: destinationAddress2,
		},
	}
}

// Register the account as a Liquidity Provider.
// Account roles are immutable once registered.
func MakeRegisterLpAccountCall() types.RuntimeCall {
	return types.RuntimeCall{
		IsLiquidityProvider: true,
		AsLiquidityProviderField0: &types.PalletCfLpPalletCall{
			IsRegisterLpAccount: true,
		},
	}
}

// Sets the lifetime of liquidity deposit channels.
//
// # Requires Governance
//
// ## Events
//
// - [On update](Event::LpTtlSet)
func MakeSetLpTtlCall(ttl0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsLiquidityProvider: true,
		AsLiquidityProviderField0: &types.PalletCfLpPalletCall{
			IsSetLpTtl:     true,
			AsSetLpTtlTtl0: ttl0,
		},
	}
}

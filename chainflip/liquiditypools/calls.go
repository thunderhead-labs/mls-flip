package liquiditypools

import (
	types1 "github.com/centrifuge/go-substrate-rpc-client/v4/types"
	types "github.com/thunderhead-labs/mls-flip/chainflip/types"
)

// Updates the buy interval.
//
// ## Events
//
// - [UpdatedBuyInterval](Event::UpdatedBuyInterval)
//
// ## Errors
//
// - [BadOrigin](frame_system::BadOrigin)
// - [ZeroBuyIntervalNotAllowed](pallet_cf_pools::Error::ZeroBuyIntervalNotAllowed)
func MakeUpdateBuyIntervalCall(newBuyInterval0 uint32) types.RuntimeCall {
	return types.RuntimeCall{
		IsLiquidityPools: true,
		AsLiquidityPoolsField0: &types.PalletCfPoolsPalletCall{
			IsUpdateBuyInterval:                true,
			AsUpdateBuyIntervalNewBuyInterval0: newBuyInterval0,
		},
	}
}

// Enable or disable an exchange pool.
// Requires Governance.
//
// ## Events
//
// - [On update](Event::PoolStateUpdated)
//
// ## Errors
//
// - [BadOrigin](frame_system::BadOrigin)
// - [PoolDoesNotExist](pallet_cf_pools::Error::PoolDoesNotExist)
func MakeUpdatePoolEnabledCall(unstableAsset0 types.Asset1, enabled1 bool) types.RuntimeCall {
	return types.RuntimeCall{
		IsLiquidityPools: true,
		AsLiquidityPoolsField0: &types.PalletCfPoolsPalletCall{
			IsUpdatePoolEnabled:               true,
			AsUpdatePoolEnabledUnstableAsset0: unstableAsset0,
			AsUpdatePoolEnabledEnabled1:       enabled1,
		},
	}
}

// Create a new pool. Pools are enabled by default.
// Requires Governance.
//
// ## Events
//
// - [On success](Event::NewPoolCreated)
//
// ## Errors
//
// - [BadOrigin](frame_system::BadOrigin)
// - [InvalidFeeAmount](pallet_cf_pools::Error::InvalidFeeAmount)
// - [InvalidTick](pallet_cf_pools::Error::InvalidTick)
// - [InvalidInitialPrice](pallet_cf_pools::Error::InvalidInitialPrice)
// - [PoolAlreadyExists](pallet_cf_pools::Error::PoolAlreadyExists)
func MakeNewPoolCall(unstableAsset0 types.Asset1, feeHundredthPips1 uint32, initialSqrtPrice2 [4]uint64) types.RuntimeCall {
	return types.RuntimeCall{
		IsLiquidityPools: true,
		AsLiquidityPoolsField0: &types.PalletCfPoolsPalletCall{
			IsNewPool:                  true,
			AsNewPoolUnstableAsset0:    unstableAsset0,
			AsNewPoolFeeHundredthPips1: feeHundredthPips1,
			AsNewPoolInitialSqrtPrice2: initialSqrtPrice2,
		},
	}
}

// Collects and mints a range order.
//
// ## Events
//
// - [On success](Event::RangeOrderMinted)
// - [On success](Event::AccountDebited)
// - [On success](Event::AccountCredited)
//
// ## Errors
//
// - [BadOrigin](frame_system::BadOrigin)
// - [PoolDoesNotExist](pallet_cf_pools::Error::PoolDoesNotExist)
// - [PoolDisabled](pallet_cf_pools::Error::PoolDisabled)
// - [InvalidTickRange](pallet_cf_pools::Error::InvalidTickRange)
// - [PositionDoesNotExist](pallet_cf_pools::Error::PositionDoesNotExist)
// - [MaximumGrossLiquidity](pallet_cf_pools::Error::MaximumGrossLiquidity)
// - [InsufficientBalance](pallet_cf_lp::Error::InsufficientBalance)
func MakeCollectAndMintRangeOrderCall(unstableAsset0 types.Asset1, priceRangeInTicks1 types.Range, liquidity2 types1.U128) types.RuntimeCall {
	return types.RuntimeCall{
		IsLiquidityPools: true,
		AsLiquidityPoolsField0: &types.PalletCfPoolsPalletCall{
			IsCollectAndMintRangeOrder:                   true,
			AsCollectAndMintRangeOrderUnstableAsset0:     unstableAsset0,
			AsCollectAndMintRangeOrderPriceRangeInTicks1: priceRangeInTicks1,
			AsCollectAndMintRangeOrderLiquidity2:         liquidity2,
		},
	}
}

// Collects and burns a range order.
//
// ## Events
//
// - [On success](Event::RangeOrderBurned)
// - [On success](Event::AccountCredited)
//
// ## Errors
//
// - [BadOrigin](frame_system::BadOrigin)
// - [PoolDoesNotExist](pallet_cf_pools::Error::PoolDoesNotExist)
// - [PoolDisabled](pallet_cf_pools::Error::PoolDisabled)
// - [InvalidTickRange](pallet_cf_pools::Error::InvalidTickRange)
// - [PositionDoesNotExist](pallet_cf_pools::Error::PositionDoesNotExist)
// - [PositionLacksLiquidity](pallet_cf_pools::Error::PositionLacksLiquidity)
func MakeCollectAndBurnRangeOrderCall(unstableAsset0 types.Asset1, priceRangeInTicks1 types.Range, liquidity2 types1.U128) types.RuntimeCall {
	return types.RuntimeCall{
		IsLiquidityPools: true,
		AsLiquidityPoolsField0: &types.PalletCfPoolsPalletCall{
			IsCollectAndBurnRangeOrder:                   true,
			AsCollectAndBurnRangeOrderUnstableAsset0:     unstableAsset0,
			AsCollectAndBurnRangeOrderPriceRangeInTicks1: priceRangeInTicks1,
			AsCollectAndBurnRangeOrderLiquidity2:         liquidity2,
		},
	}
}

// Collects and mints a limit order.
//
// ## Events
//
// - [On success](Event::RangeOrderMinted)
// - [On success](Event::AccountDebited)
// - [On success](Event::AccountCredited)
//
// ## Errors
//
// - [BadOrigin](frame_system::BadOrigin)
// - [PoolDoesNotExist](pallet_cf_pools::Error::PoolDoesNotExist)
// - [PoolDisabled](pallet_cf_pools::Error::PoolDisabled)
// - [InvalidTickRange](pallet_cf_pools::Error::InvalidTickRange)
// - [PositionDoesNotExist](pallet_cf_pools::Error::PositionDoesNotExist)
// - [MaximumGrossLiquidity](pallet_cf_pools::Error::MaximumGrossLiquidity)
func MakeCollectAndMintLimitOrderCall(unstableAsset0 types.Asset1, order1 types.Order, priceAsTick2 int32, amount3 types1.U128) types.RuntimeCall {
	return types.RuntimeCall{
		IsLiquidityPools: true,
		AsLiquidityPoolsField0: &types.PalletCfPoolsPalletCall{
			IsCollectAndMintLimitOrder:               true,
			AsCollectAndMintLimitOrderUnstableAsset0: unstableAsset0,
			AsCollectAndMintLimitOrderOrder1:         order1,
			AsCollectAndMintLimitOrderPriceAsTick2:   priceAsTick2,
			AsCollectAndMintLimitOrderAmount3:        amount3,
		},
	}
}

// Collects and burns a limit order.
//
// ## Events
//
// - [On success](Event::RangeOrderBurned)
// - [On success](Event::AccountDebited)
// - [On success](Event::AccountCredited)
//
// ## Errors
//
// - [BadOrigin](frame_system::BadOrigin)
// - [PoolDoesNotExist](pallet_cf_pools::Error::PoolDoesNotExist)
// - [PoolDisabled](pallet_cf_pools::Error::PoolDisabled)
// - [InvalidTickRange](pallet_cf_pools::Error::InvalidTickRange)
// - [PositionDoesNotExist](pallet_cf_pools::Error::PositionDoesNotExist)
// - [PositionLacksLiquidity](pallet_cf_pools::Error::PositionLacksLiquidity)
func MakeCollectAndBurnLimitOrderCall(unstableAsset0 types.Asset1, order1 types.Order, priceAsTick2 int32, amount3 types1.U128) types.RuntimeCall {
	return types.RuntimeCall{
		IsLiquidityPools: true,
		AsLiquidityPoolsField0: &types.PalletCfPoolsPalletCall{
			IsCollectAndBurnLimitOrder:               true,
			AsCollectAndBurnLimitOrderUnstableAsset0: unstableAsset0,
			AsCollectAndBurnLimitOrderOrder1:         order1,
			AsCollectAndBurnLimitOrderPriceAsTick2:   priceAsTick2,
			AsCollectAndBurnLimitOrderAmount3:        amount3,
		},
	}
}

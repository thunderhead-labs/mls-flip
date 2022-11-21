package test

import (
  "context"
  
  "github.com/thunderhead-labs/mls/test"

  "github.com/ethereum/go-ethereum/ethclient"
  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"

  burnerContract "github.com/thunderhead-labs/stflip/contracts/burner"
  erc20Contract "github.com/thunderhead-labs/stflip/contracts/erc20"
)

// Create FLIP and Burner contracts
func InitializeBurnerContracts(client *ethclient.Client, stflipAddress common.Address) (common.Address, common.Address, error) {
  flipAddress, _, _, err := erc20Contract.DeployErc20(bind.NewKeyedTransactor(test.RebaserKey), client)
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  burnerAddress, tx, _, err := burnerContract.DeployBurner(bind.NewKeyedTransactor(test.RebaserKey), client, stflipAddress, common.HexToAddress("0x0000000000000000000000000000000000000000"), flipAddress)
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  _, err = bind.WaitDeployed(context.Background(), client, tx)
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  return flipAddress, burnerAddress, nil
}

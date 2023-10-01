// SPDX-License-Identifier: MIT
pragma solidity 0.8.7;

import "./IERC20.sol";

contract Rebaser {
  uint256 public epoch_;
  uint256[] public validatorBalances_;
  bytes32[] public addresses_;
  bool public takeFee_;

  function rebase(uint256 epoch, uint256[] calldata validatorBalances, bytes32[] calldata addresses, bool takeFee) external {
    epoch_ = epoch;
    validatorBalances_ = validatorBalances;
    addresses_ = addresses;
    takeFee_ = takeFee;
  }
}


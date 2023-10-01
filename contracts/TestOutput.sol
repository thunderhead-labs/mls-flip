
// SPDX-License-Identifier: MIT
pragma solidity 0.8.7;

import "./IERC20.sol";

contract Output {
  bytes32[] public validators;

  constructor(bytes32[] memory _validators) {
    validators = _validators;
  }

  function getValidators() external view returns (bytes32[] memory) {
    return validators;
  }
}


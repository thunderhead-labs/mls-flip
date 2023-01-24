pragma solidity 0.8.7;

abstract contract stFlip {
    uint256 public yamsScalingFactor;
    function initSupply() external virtual returns (uint256);
    function setRebase(uint256 epoch, uint256 value) external virtual returns (uint256);
    uint256 public internalDecimals;
}

abstract contract Burner {
    function totalPendingBurns() external virtual returns (uint256);
}

interface IERC20 {
    function balanceOf(address) external view returns (uint256);
}

contract Rebaser {
    address public gov;
    address public pendingGov;
    address public rebaser;
    address public output;
    stFlip public stflip;
    Burner public burner;
    IERC20 public flip;

    constructor(address stflip_, address burner_, address flip_, address output_, address rebaser_, address gov_) {
        stflip = stFlip(stflip_);
        burner = Burner(burner_);
        rebaser = rebaser_;
        gov = gov_;
        flip = IERC20(flip_);
        output = output_;
    }

    event NewPendingGov(address oldPendingGov, address newPendingGov);

    event NewGov(address oldGov, address newGov);

    event NewRebaser(address oldRebaser, address newRebaser);

    event SetRebase(address to, uint256 amount);

    modifier onlyGov() {
        require(msg.sender == gov);
        _;
    }

    modifier onlyRebaser() {
        require(msg.sender == rebaser || msg.sender == gov);
        _;
    }

    function _setPendingGov(address pendingGov_)
        external
        onlyGov
    {
        address oldPendingGov = pendingGov;
        pendingGov = pendingGov_;
        emit NewPendingGov(oldPendingGov, pendingGov_);
    }

    function _acceptGov()
        external
    {
        require(msg.sender == pendingGov, "!pending");
        address oldGov = gov;
        gov = pendingGov;
        pendingGov = address(0);
        emit NewGov(oldGov, gov);
    }

    function _setRebaser(address rebaser_)
        external
        onlyGov
    {
        address oldRebaser = rebaser_;
        rebaser = rebaser_;
        emit NewRebaser(oldRebaser, rebaser_);
    }

    function setRebase(uint256 epoch, uint256 offchainBalance)
        external
        onlyRebaser
        returns (uint256) 
    {
        uint256 pendingBurns = burner.totalPendingBurns();
        uint256 underlying = stflip.initSupply();
        uint256 outputBalance = flip.balanceOf(output);

        uint256 fragments = (offchainBalance - pendingBurns + outputBalance) * stflip.internalDecimals();

        return stflip.setRebase(epoch, fragments/underlying);
    }
}


# Contracts

There are only two unique contracts to mls-flip

## Rebaser

The contract that creates the rebase factor based off the offchain balance.


## Architecture

```mermaid
sequenceDiagram
MLS-->Rebaser: Submits the balance of all the nodes, holders, EXCLUDING the output
Rebaser-->Burner: Gets total burns
Rebaser-->Output: Gets the balance of the output
Rebaser-->stFLIP: SetRebase(epoch, rebase Calulation)
```

$$
factor=\frac{(offChainBal-pendingBurns+outputBalance)\cdot internalDecimals}{underlying}
$$

## Burner

This outlines the spec for the burn contract and its mechanics. This method allows the burn contract to have an `O(1)` complexity, which is needed as the contract needs to be gas efficient (its on ethereum).

**Variables**

`balance: int # this is the balance of the contract at any given point`

`redeemed: int # the number of tokens that have been redeemed`

```
type burn struct {
	address: string
	amount: int
	completed: bool
}
```

`burns: List[burn] # the list of all burns`

`sums: List[int] # the sum of all the tokens for burns up to that point. For example if the burns are [1, 3, 5] then sums[1] == 4.`

**Calculation**

$available = balance-(sums[id-1]-redeemed)$

**Example**
Let's say the state of the contract is:

```
balance: 12
redeemed: 5
burns: [{"0xfoo", 2, true}, {"0xbar", 3, true}, {"0xfoobar", 3, false}, {"0xfoooo", 10, false}]
sums: [2, 5, 8, 18]
```

User `0xfoobar` wants to redeem his burn of three tokens, it would succeed

$valid=8-5\le12=true$
However, if `0xfoooo` wants to redeem their burn, it would succeed, but it would only fill 9 rather than all ten

$valid=18-5\le12=false$

# Rebaser

An overview of the rebaser contract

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

# mls-flip

The [Chainflip](https://chainflip.io) implementation of [MLS](https://github.com/thunderhead-labs/mls)

## Setup

### Install

Create source directory

`mkdir -p $GOPATH/src/github.com/thunderhead-labs && cd $GOPATH/src/github.com/thunderhead-labs`

Download src

`git clone https://github.com/thunderhead-labs/mls-flip.git && cd mls-flip`

This packages uses [private modules](https://medium.com/cloud-native-the-gathering/go-modules-with-private-git-repositories-dfe795068db4), which means there is some authentication you need to do before you can install and build the project. Although there are a [couple ways](https://go.dev/doc/faq#git_https) to authenticate the best one (in my opinion) is to use the netrc. Add this line to your `$HOME/.netrc`

```
machine github.com username <github username> password <api key>
```
Build

`go build -o $GOPATH/bin/stflip $GOPATH/src/github.com/thunderhead-labs/mls-flip/main.go`



## Usage

### Configuration

The configuration file should look like this:

```json
{
  "mls_config": {
    "mls_address": "<address of the stflip/mls contract>",
    "rebaser_pk": "<the rebaser private key>",
    "primary_node": "wss://eth-goerli.g.alchemy.com/v2/<your api key>",
    "reward_share": 0,
    "evm_reorg_protection": 0,
    "offchain_reorg_protection": 0,
    "rebase_interval": "<rebase frequence (in blocks)>",
    "db_path": "<database path>",
    "chain_id": "<chain id of the primary node, 1 for mainnet>"
  },
  "burner_config": {
    "burner_address": "<burner address>"
  },
  "minter_config": {},
  "oracle_config": {
    "flip_address": "<flip ERC20 contract address>",
    "node_url": "<chainflip node url>",
    "api_url": "<chainflip indexer node url>"
  },
  "rebaser_config": {
    "rebaser_address": "<rebaser address>"
  },
  "logger_config": {
    "telegram_token": "<telegram api token>",
    "telegram_chat": "<telegram group chat id>",
    "slack_token": "<slack api token>",
    "slack_channel": "stflip-updates"
  }
}
```

### CLI

#### Initialize

Initialize the database and create necessary tables

`stflip initialize --config <path-to-config>`

#### Start

Start the main rebase loop

`stflip start --config <path-to-config>`

#### Utils

Helpful utility functions

##### Import nodes

Import nodes from a text file into the database.

Create a file (by default `nodes.txt`)
```
0x-node-address
0x-node2-address
```

`stflip util import-nodes --file nodes.txt`

##### Import holders

Import holders from a text file into the database.

Create a file (by default `holders.txt`)
```
0x-holder-address
0x-holder2-address
```

`stflip util import-holders --file holders.txt`


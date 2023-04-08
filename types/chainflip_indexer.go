package types

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"math/big"

	"github.com/sethgrid/pester"
)

type ChainflipIndexer struct {
	ApiUrl string `json:"api_url"`
}

func NewChainflipIndexer(apiUrl string) *ChainflipIndexer {
	return &ChainflipIndexer{
		ApiUrl: apiUrl,
	}
}

// jsonrpc request
type GetBalancePayload struct {
	Address         string `json:"address"`
	EthereumHeight  int64  `json:"ethereum_height"`
	ChainflipHeight uint64 `json:"chainflip_height"`
	RewardAddress   string `json:"reward_address"`
	StakeAddress    string `json:"stake_address"`
}

type JSONRPCRequest struct {
	Jsonrpc string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
	Id      int64  `json:"id"`
}

// jsonrpc response
type JSONRPCResponse struct {
	Jsonrpc string        `json:"jsonrpc"`
	Result  any           `json:"result"`
	Id      int64         `json:"id"`
	Error   *JSONRPCError `json:"error"`
}

type JSONRPCError struct {
	Code    int64  `json:"code"`
	Message string `json:"message"`
}

// jsonrpc response
type GetBalanceResponse struct {
	Address       string   `json:"address"`
	StakedBalance *big.Int `json:"staked_balance"`
	Rewards       *big.Int `json:"rewards"`
}

func (c *ChainflipIndexer) GetBalance(address string, ethereumHeight int64, chainflipHeight uint64, rewardAddress string, stakeAddress string) (*big.Int, *big.Int, error) {
	// send and jsonrpc request to the chainflip indexer
	jsonrpcUrl := c.ApiUrl + "/api/v1/jsonrpc"

	getBalancePayload := &GetBalancePayload{
		Address:         address,
		EthereumHeight:  ethereumHeight,
		ChainflipHeight: chainflipHeight,
		RewardAddress:   rewardAddress,
		StakeAddress:    stakeAddress,
	}

	// create the jsonrpc request
	payload := &JSONRPCRequest{
		Jsonrpc: "2.0",
		Method:  "get_balance",
		Params:  getBalancePayload,
		Id:      1,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		fmt.Println("error marshalling jsonrpc request")
		return nil, nil, err
	}

	resp, err := pester.Post(jsonrpcUrl, "application/json", bytes.NewBuffer(payloadBytes))
	if err != nil {
		fmt.Println("error sending jsonrpc request")
		return nil, nil, err
	}

	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("error reading jsonrpc response")
		return nil, nil, err
	}

	var jsonrpcResponse JSONRPCResponse
	jsonrpcResponse.Result = &GetBalanceResponse{}
	err = json.Unmarshal(body, &jsonrpcResponse)
	if err != nil {
		fmt.Println(string(body))
		fmt.Println("error unmarshalling jsonrpc response")
		return nil, nil, err
	}

	if jsonrpcResponse.Error != nil {
		fmt.Println("error in jsonrpc response")
		return nil, nil, errors.New(jsonrpcResponse.Error.Message)
	}

	// get the balance
	fmt.Println(string(body), chainflipHeight)
	// convert jsonrpcResponse.Result into a GetBalanceResponse
	result := jsonrpcResponse.Result.(*GetBalanceResponse)

	return result.StakedBalance, result.Rewards, nil
}

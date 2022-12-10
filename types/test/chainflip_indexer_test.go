package test 

import (
  "testing"
  "net/http"
  "encoding/json"
  "math/big"

  "github.com/thunderhead-labs/stflip/types"
)

func GetBalance(w http.ResponseWriter, r *http.Request) {
  // unmarshal request and get the GetBalancePayload
  var request types.JSONRPCRequest
  err := json.NewDecoder(r.Body).Decode(&request)
  if err != nil {
    return
  }
  
  // get the payload
  payload := request.Params.(map[string]interface{})
  address := payload["address"].(string)

  response := &types.JSONRPCResponse{
    Jsonrpc: "2.0",
    Result: types.GetBalanceResponse{
      Address: address,
      StakedBalance: new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
      Rewards: new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
    },
    Id: request.Id,
  }
    
  // write the response
  w.Header().Set("Content-Type", "application/json")
  json.NewEncoder(w).Encode(response)

  return
}

func CreateTestServer() {
  // json-rpc server
  entrypoint := "/api/v1/jsonrpc"

  // create the server
  mux := http.NewServeMux()
  mux.HandleFunc(entrypoint, GetBalance)
  server := &http.Server{
    Addr: ":8080",
    Handler: mux,
  }

  // start the server
  go server.ListenAndServe()
}

func CreateTestIndexer() *types.ChainflipIndexer {
  CreateTestServer()
  return &types.ChainflipIndexer{
    ApiUrl: "http://localhost:8080",
  }
}

func TestServer(t *testing.T) {
  indexer := CreateTestIndexer()

  balance, _, err := indexer.GetBalance("0x123", 100, 100)
  if err != nil {
    t.Fatal(err)
  }

  b := balance.Int64()
  if b != 1000000000000000000 {
    t.Fatal("balance is not 10e18", balance)
  }
}

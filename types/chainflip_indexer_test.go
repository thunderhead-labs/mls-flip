package types

import (
  "testing"
  "net/http"
  "encoding/json"
  "math/big"
)

func GetBalance(w http.ResponseWriter, r *http.Request) {
  // unmarshal request and get the GetBalancePayload
  var request JSONRPCRequest
  err := json.NewDecoder(r.Body).Decode(&request)
  if err != nil {
    return
  }
  
  // get the payload
  payload := request.Params.(map[string]interface{})
  address := payload["address"].(string)

  response := &JSONRPCResponse{
    Jsonrpc: "2.0",
    Result: GetBalanceResponse{
      Address: address,
      StakedBalance: big.NewInt(10000),
      Rewards: big.NewInt(1000),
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

func CreateTestIndexer() *ChainflipIndexer {
  CreateTestServer()
  return &ChainflipIndexer{
    "http://localhost:8080/",
  }
}

func TestServer(t *testing.T) {
  indexer := CreateTestIndexer()

  balance, err := indexer.GetBalance("0x123", 100, 100)
  if err != nil {
    t.Fatal(err)
  }

  b := balance.Int64()
  if b != 10000 {
    t.Fatal("balance is not 10000", balance)
  }
}

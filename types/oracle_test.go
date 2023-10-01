package types

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math/big"
	"net/http"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/thunderhead-labs/mls/test"

	"github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"

	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
	"github.com/thunderhead-labs/mls-flip/contracts/testoutput"
)

type response struct {
	Jsonrpc string `json:"jsonrpc"`
	Result  string `json:"result"`
	Id      int    `json:"id"`
}

func CreateNode(balance big.Int, url string, port int) error {
	acc := types1.FlipAccount{
		Balance: types.NewU128(balance),
	}

	res, err := codec.EncodeToHex(acc)
	if err != nil {
		return err
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
			return
		}

		// read and print request body
		var req map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fmt.Println(req)

		if req["method"] == "state_getMetadata" {
			// open cf-meta.json and return it
			f, err := ioutil.ReadFile("cf-meta.json")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.Write(f)
		} else if req["method"] == "state_getStorage" {
			resp := response{
				Jsonrpc: "2.0",

				Result: res,
				Id:     1,
			}

			jsonData, err := json.Marshal(resp)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.Write(jsonData)
		}
	})

	go http.ListenAndServe(fmt.Sprintf(":%v", port), nil)

	return nil
}

func TestGetBalances(t *testing.T) {
	m, err := test.CreateTestMLS(t, "test-get-balances")
	if err != nil {
		t.Fatal(err)
	}

	addresses := make([][32]byte, 3)

	// generate addresses with 3 byteaddresses (e.g. 0x00000000000000)
	for i := 0; i < 3; i++ {
		a := [32]byte{byte(i), 0, 0, 0, 0, 0, 0, 0, 0, 0}
		addresses[i] = a
	}

	o, tx, _, err := testoutput.DeployTestoutput(auth, m.NodeAggregator, addresses)
	if err != nil {
		t.Fatal(err)
	}

	_, err = bind.WaitDeployed(m.Ctx, m.NodeAggregator, tx)
	if err != nil {
		t.Fatal(err)
	}

	err = CreateNode(*big.NewInt(1e18), "http://localhost", 8080)
	if err != nil {
		t.Fatal(err)
	}

	m.InitializeState()

	m.CurrentTx = m.DB.Begin()

	oracle := NewOracle(&OracleConfig{
		NodeURL:       "http://localhost:8080",
		OutputAddress: o.Hex(),
	})

	m.Oracle = oracle
	err = oracle.Initialize(m)
	if err != nil {
		t.Fatal(err)
	}

	height, err := m.NodeAggregator.BlockNumber(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	balances, addresses_, err := oracle.GetAllBalances(height)
	if err != nil {
		t.Fatal(err)
	}

	for i, address := range addresses_ {
		if address != addresses[i] {
			t.Fatal("addresses don't match")
		}

		if balances[i].String() != big.NewInt(1e18).String() {
			t.Fatal("balances don't match")
		}
	}
}

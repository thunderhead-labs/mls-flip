package types

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math/big"
	"net/http"
	"testing"

	"github.com/thunderhead-labs/mls/test"

	"github.com/centrifuge/go-substrate-rpc-client/v4/types"
	codec "github.com/centrifuge/go-substrate-rpc-client/v4/types/codec"

	types1 "github.com/thunderhead-labs/mls-flip/chainflip/types"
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

	err = CreateNode(*big.NewInt(1e18), "http://localhost", 8080)
	if err != nil {
		t.Fatal(err)
	}

	m.InitializeState()

	m.CurrentTx = m.DB.Begin()

	oracle := NewOracle(&OracleConfig{
		NodeURL: "http://localhost:8080",
	})

	m.Oracle = oracle
	err = oracle.Initialize(m)
	if err != nil {
		t.Fatal(err)
	}

	m.Config.RewardShare = 0.5

	numNodes := 3

	nodes := make([]Node, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = Node{
			Address: "cFHsUq1uK5opJudRDczhdPVj6LGoVTqYsfj71tbHfKsTB15js",
		}
	}

	if err := m.CurrentTx.Create(&nodes).Error; err != nil {
		t.Fatal(err)
	}

	balance, err := oracle.GetBalances(0)
	if err != nil {
		t.Fatal(err)
	}

	t.Log(balance.String())

	if balance.Cmp(new(big.Int).Mul(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil), big.NewInt(int64(numNodes)))) != 0 {
		t.Fatal("balance != 3e18", balance)
	}
}

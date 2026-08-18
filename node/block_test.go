package node

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"toy-blockchain/blockchain"
	"toy-blockchain/keys"
	"toy-blockchain/ledger"
)

func TestNodeAcceptsValidBlock(t *testing.T) {
	source := blockchain.NewBlockchain()

	source.AddBlock([]ledger.Transaction{
		{
			Sender:    "SYSTEM",
			Recipient: "alice",
			Amount:    50,
		},
	})

	incoming := source.Blocks[1]

	target := New(
		"",
		nil,
		blockchain.NewBlockchain(),
		keys.NewEmpty("test.json"),
	)

	server := httptest.NewServer(target.Handler())
	defer server.Close()

	body, err := json.Marshal(incoming)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := http.Post(
		server.URL+"/blocks",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf(
			"expected HTTP 202, got %d",
			resp.StatusCode,
		)
	}

	target.mu.RLock()
	height := len(target.Chain.Blocks) - 1
	target.mu.RUnlock()

	if height != 1 {
		t.Fatalf(
			"expected target height 1, got %d",
			height,
		)
	}
}

func TestNodeIgnoresDuplicateBlock(t *testing.T) {
	source := blockchain.NewBlockchain()

	source.AddBlock([]ledger.Transaction{
		{
			Sender:    "SYSTEM",
			Recipient: "alice",
			Amount:    50,
		},
	})

	incoming := source.Blocks[1]

	target := New(
		"",
		nil,
		blockchain.NewBlockchain(),
		keys.NewEmpty("test.json"),
	)

	server := httptest.NewServer(target.Handler())
	defer server.Close()

	send := func() *http.Response {
		body, err := json.Marshal(incoming)
		if err != nil {
			t.Fatal(err)
		}

		resp, err := http.Post(
			server.URL+"/blocks",
			"application/json",
			bytes.NewReader(body),
		)
		if err != nil {
			t.Fatal(err)
		}

		return resp
	}

	first := send()
	first.Body.Close()

	if first.StatusCode != http.StatusAccepted {
		t.Fatalf(
			"expected first block to return 202, got %d",
			first.StatusCode,
		)
	}

	second := send()
	second.Body.Close()

	if second.StatusCode != http.StatusOK {
		t.Fatalf(
			"expected duplicate block to return 200, got %d",
			second.StatusCode,
		)
	}

	target.mu.RLock()
	height := len(target.Chain.Blocks) - 1
	target.mu.RUnlock()

	if height != 1 {
		t.Fatalf(
			"duplicate block must not increase height, got %d",
			height,
		)
	}
}

func TestNodeRejectsTamperedBlock(t *testing.T) {
	source := blockchain.NewBlockchain()

	source.AddBlock([]ledger.Transaction{
		{
			Sender:    "SYSTEM",
			Recipient: "alice",
			Amount:    50,
		},
	})

	incoming := source.Blocks[1]
	incoming.Transactions[0].Amount = 999999

	target := New(
		"",
		nil,
		blockchain.NewBlockchain(),
		keys.NewEmpty("test.json"),
	)

	server := httptest.NewServer(target.Handler())
	defer server.Close()

	body, err := json.Marshal(incoming)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := http.Post(
		server.URL+"/blocks",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf(
			"expected tampered block to return HTTP 400, got %d",
			resp.StatusCode,
		)
	}

	target.mu.RLock()
	height := len(target.Chain.Blocks) - 1
	target.mu.RUnlock()

	if height != 0 {
		t.Fatalf(
			"tampered block changed target chain, height=%d",
			height,
		)
	}
}

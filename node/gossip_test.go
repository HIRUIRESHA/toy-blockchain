package node

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"toy-blockchain/blockchain"
	"toy-blockchain/keys"
	"toy-blockchain/ledger"
)

func newFundedTestChain(t *testing.T, address string) *blockchain.Blockchain {
	t.Helper()

	bc := blockchain.NewBlockchain()

	if !bc.RequestFaucet(address) {
		t.Fatal("failed to fund test account")
	}

	return bc
}

func waitForPendingCount(
	t *testing.T,
	n *Node,
	expected int,
) {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		n.mu.RLock()
		count := len(n.Chain.PendingTransactions)
		n.mu.RUnlock()

		if count == expected {
			return
		}

		time.Sleep(20 * time.Millisecond)
	}

	n.mu.RLock()
	actual := len(n.Chain.PendingTransactions)
	n.mu.RUnlock()

	t.Fatalf(
		"expected pending count %d, got %d",
		expected,
		actual,
	)
}

func postGossipTransaction(
	t *testing.T,
	url string,
	tx ledger.Transaction,
) *http.Response {
	t.Helper()

	body, err := json.Marshal(tx)
	if err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest(
		http.MethodPost,
		url+"/transactions",
		bytes.NewReader(body),
	)
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Blockchain-Gossip", "true")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	return resp
}

func TestTransactionGossipToPeer(t *testing.T) {
	alicePublic, alicePrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	bobPublic, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	aliceAddress := ledger.AddressFromPublicKey(alicePublic)
	bobAddress := ledger.AddressFromPublicKey(bobPublic)

	nodeA := New(
		"",
		nil,
		newFundedTestChain(t, aliceAddress),
		keys.NewEmpty("test-a.json"),
	)

	nodeB := New(
		"",
		nil,
		newFundedTestChain(t, aliceAddress),
		keys.NewEmpty("test-b.json"),
	)

	serverA := httptest.NewServer(nodeA.Handler())
	defer serverA.Close()

	serverB := httptest.NewServer(nodeB.Handler())
	defer serverB.Close()

	nodeA.mu.Lock()
	nodeA.Peers = []string{serverB.URL}
	nodeA.mu.Unlock()

	tx := ledger.SignTransaction(
		ledger.Transaction{
			Recipient: bobAddress,
			Amount:    10,
		},
		alicePrivate,
	)

	resp := postGossipTransaction(
		t,
		serverA.URL,
		tx,
	)
	resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf(
			"expected node A to accept transaction, got HTTP %d",
			resp.StatusCode,
		)
	}

	waitForPendingCount(t, nodeA, 1)
	waitForPendingCount(t, nodeB, 1)

	nodeB.mu.RLock()
	received := nodeB.Chain.PendingTransactions[0]
	nodeB.mu.RUnlock()

	if ledger.TransactionID(received) != ledger.TransactionID(tx) {
		t.Fatal("peer received a different transaction")
	}
}

func TestTransactionGossipAcrossThreeNodes(t *testing.T) {
	alicePublic, alicePrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	bobPublic, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	aliceAddress := ledger.AddressFromPublicKey(alicePublic)
	bobAddress := ledger.AddressFromPublicKey(bobPublic)

	nodeA := New(
		"",
		nil,
		newFundedTestChain(t, aliceAddress),
		keys.NewEmpty("test-a.json"),
	)

	nodeB := New(
		"",
		nil,
		newFundedTestChain(t, aliceAddress),
		keys.NewEmpty("test-b.json"),
	)

	nodeC := New(
		"",
		nil,
		newFundedTestChain(t, aliceAddress),
		keys.NewEmpty("test-c.json"),
	)

	serverA := httptest.NewServer(nodeA.Handler())
	defer serverA.Close()

	serverB := httptest.NewServer(nodeB.Handler())
	defer serverB.Close()

	serverC := httptest.NewServer(nodeC.Handler())
	defer serverC.Close()

	nodeA.mu.Lock()
	nodeA.Peers = []string{serverB.URL}
	nodeA.mu.Unlock()

	nodeB.mu.Lock()
	nodeB.Peers = []string{
		serverA.URL,
		serverC.URL,
	}
	nodeB.mu.Unlock()

	nodeC.mu.Lock()
	nodeC.Peers = []string{serverB.URL}
	nodeC.mu.Unlock()

	tx := ledger.SignTransaction(
		ledger.Transaction{
			Recipient: bobAddress,
			Amount:    7,
		},
		alicePrivate,
	)

	resp := postGossipTransaction(
		t,
		serverA.URL,
		tx,
	)
	resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf(
			"expected node A to accept transaction, got HTTP %d",
			resp.StatusCode,
		)
	}

	waitForPendingCount(t, nodeA, 1)
	waitForPendingCount(t, nodeB, 1)
	waitForPendingCount(t, nodeC, 1)
}

func TestTransactionGossipDeduplication(t *testing.T) {
	alicePublic, alicePrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	bobPublic, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	aliceAddress := ledger.AddressFromPublicKey(alicePublic)
	bobAddress := ledger.AddressFromPublicKey(bobPublic)

	nodeA := New(
		"",
		nil,
		newFundedTestChain(t, aliceAddress),
		keys.NewEmpty("test-a.json"),
	)

	nodeB := New(
		"",
		nil,
		newFundedTestChain(t, aliceAddress),
		keys.NewEmpty("test-b.json"),
	)

	serverA := httptest.NewServer(nodeA.Handler())
	defer serverA.Close()

	serverB := httptest.NewServer(nodeB.Handler())
	defer serverB.Close()

	nodeA.mu.Lock()
	nodeA.Peers = []string{serverB.URL}
	nodeA.mu.Unlock()

	nodeB.mu.Lock()
	nodeB.Peers = []string{serverA.URL}
	nodeB.mu.Unlock()

	tx := ledger.SignTransaction(
		ledger.Transaction{
			Recipient: bobAddress,
			Amount:    5,
		},
		alicePrivate,
	)

	firstResponse := postGossipTransaction(
		t,
		serverA.URL,
		tx,
	)
	firstResponse.Body.Close()

	waitForPendingCount(t, nodeA, 1)
	waitForPendingCount(t, nodeB, 1)

	secondResponse := postGossipTransaction(
		t,
		serverA.URL,
		tx,
	)
	secondResponse.Body.Close()

	time.Sleep(200 * time.Millisecond)

	nodeA.mu.RLock()
	aCount := len(nodeA.Chain.PendingTransactions)
	nodeA.mu.RUnlock()

	nodeB.mu.RLock()
	bCount := len(nodeB.Chain.PendingTransactions)
	nodeB.mu.RUnlock()

	if aCount != 1 {
		t.Fatalf(
			"node A should contain transaction once, got %d copies",
			aCount,
		)
	}

	if bCount != 1 {
		t.Fatalf(
			"node B should contain transaction once, got %d copies",
			bCount,
		)
	}
}

func TestNodeRejectsInvalidSignature(t *testing.T) {
	alicePublic, alicePrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	bobPublic, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	aliceAddress := ledger.AddressFromPublicKey(alicePublic)
	bobAddress := ledger.AddressFromPublicKey(bobPublic)

	n := New(
		"",
		nil,
		newFundedTestChain(t, aliceAddress),
		keys.NewEmpty("test.json"),
	)

	server := httptest.NewServer(n.Handler())
	defer server.Close()

	tx := ledger.SignTransaction(
		ledger.Transaction{
			Recipient: bobAddress,
			Amount:    10,
		},
		alicePrivate,
	)

	// Tamper with the transaction after it was signed.
	tx.Amount = 999

	resp := postGossipTransaction(
		t,
		server.URL,
		tx,
	)
	resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf(
			"expected invalid signature to return HTTP 400, got %d",
			resp.StatusCode,
		)
	}

	n.mu.RLock()
	count := len(n.Chain.PendingTransactions)
	n.mu.RUnlock()

	if count != 0 {
		t.Fatalf(
			"invalid transaction must not enter pending pool, got %d transactions",
			count,
		)
	}
}

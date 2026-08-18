package node

import (
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"testing"

	"toy-blockchain/blockchain"
	"toy-blockchain/keys"
	"toy-blockchain/ledger"
)

func TestNetworkConvergesAfterFork(t *testing.T) {
	alicePublic, alicePrivate, err :=
		ed25519.GenerateKey(rand.Reader)

	if err != nil {
		t.Fatal(err)
	}

	alice :=
		ledger.AddressFromPublicKey(
			alicePublic,
		)

	base := blockchain.NewBlockchain()

	if !base.RequestFaucet(alice) {
		t.Fatal("failed to fund Alice")
	}

	chainA := base.Clone()
	chainB := base.Clone()

	nodeA := New(
		"",
		nil,
		chainA,
		keys.NewEmpty("a.json"),
	)

	nodeB := New(
		"",
		nil,
		chainB,
		keys.NewEmpty("b.json"),
	)

	serverA :=
		httptest.NewServer(
			nodeA.Handler(),
		)

	defer serverA.Close()

	serverB :=
		httptest.NewServer(
			nodeB.Handler(),
		)

	defer serverB.Close()

	// Nodes begin disconnected.
	nodeA.mu.Lock()
	nodeA.Peers = nil
	nodeA.mu.Unlock()

	nodeB.mu.Lock()
	nodeB.Peers = nil
	nodeB.mu.Unlock()

	// Transaction that will exist only
	// on A's losing branch.
	orphanTx :=
		ledger.SignTransaction(
			ledger.Transaction{
				Recipient: "bob",
				Amount:    10,
			},
			alicePrivate,
		)

	accepted, duplicate :=
		nodeA.acceptTransaction(orphanTx)

	if duplicate || !accepted {
		t.Fatal(
			"node A should accept orphan transaction",
		)
	}

	if _, mined :=
		nodeA.minePending(""); !mined {

		t.Fatal(
			"node A should mine its fork block",
		)
	}

	// B builds a different and longer branch.
	nodeB.mu.Lock()

	nodeB.Chain.AddBlock(
		[]ledger.Transaction{
			{
				Sender:    "SYSTEM",
				Recipient: "miner-b1",
				Amount:    1,
			},
		},
	)

	nodeB.Chain.AddBlock(
		[]ledger.Transaction{
			{
				Sender:    "SYSTEM",
				Recipient: "miner-b2",
				Amount:    1,
			},
		},
	)

	nodeB.mu.Unlock()

	// At this point:
	//
	// A: base -> orphan block
	//
	// B: base -> B1 -> B2
	//
	// B is longer.

	nodeA.mu.Lock()
	nodeA.Peers =
		[]string{serverB.URL}
	nodeA.mu.Unlock()

	nodeB.mu.Lock()
	nodeB.Peers =
		[]string{serverA.URL}
	nodeB.mu.Unlock()

	req, err :=
		http.NewRequest(
			http.MethodPost,
			serverA.URL+"/sync",
			nil,
		)

	if err != nil {
		t.Fatal(err)
	}

	resp, err :=
		http.DefaultClient.Do(req)

	if err != nil {
		t.Fatal(err)
	}

	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf(
			"sync returned HTTP %d",
			resp.StatusCode,
		)
	}

	nodeA.mu.RLock()

	aHeight := len(nodeA.Chain.Blocks) - 1
	aHead := nodeA.Chain.Blocks[len(nodeA.Chain.Blocks)-1].Hash

	aPending :=
		append(
			[]ledger.Transaction{},
			nodeA.Chain.PendingTransactions...,
		)

	nodeA.mu.RUnlock()

	nodeB.mu.RLock()

	bHeight := len(nodeB.Chain.Blocks) - 1
	bHead := nodeB.Chain.Blocks[len(nodeB.Chain.Blocks)-1].Hash

	nodeB.mu.RUnlock()

	if aHeight != bHeight {
		t.Fatalf(
			"nodes should have same height after sync: A=%d B=%d",
			aHeight,
			bHeight,
		)
	}

	if aHead != bHead {
		t.Fatal(
			"nodes should have same head after fork resolution",
		)
	}

	if len(aPending) != 1 {
		t.Fatalf(
			"expected one orphaned transaction in A mempool, got %d",
			len(aPending),
		)
	}

	if ledger.TransactionID(aPending[0]) !=
		ledger.TransactionID(orphanTx) {

		t.Fatal(
			"wrong orphaned transaction returned to A mempool",
		)
	}
}

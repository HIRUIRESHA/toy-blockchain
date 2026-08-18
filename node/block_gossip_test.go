package node

import (
	"crypto/ed25519"
	"crypto/rand"
	"net/http/httptest"
	"testing"
	"time"

	"toy-blockchain/blockchain"
	"toy-blockchain/keys"
	"toy-blockchain/ledger"
)

func waitForHeight(t *testing.T, n *Node, expected int) {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		n.mu.RLock()
		height := len(n.Chain.Blocks) - 1
		n.mu.RUnlock()

		if height == expected {
			return
		}

		time.Sleep(20 * time.Millisecond)
	}

	n.mu.RLock()
	actual := len(n.Chain.Blocks) - 1
	n.mu.RUnlock()

	t.Fatalf(
		"expected height %d, got %d",
		expected,
		actual,
	)
}

func TestMinedBlockGossipsToPeer(t *testing.T) {
	alicePublic, alicePrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	bobPublic, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	alice := ledger.AddressFromPublicKey(alicePublic)
	bob := ledger.AddressFromPublicKey(bobPublic)

	chainA := blockchain.NewBlockchain()
	chainB := blockchain.NewBlockchain()

	if !chainA.RequestFaucet(alice) {
		t.Fatal("failed to fund chain A")
	}

	fundingBlock := chainA.Blocks[1]

	ok, msg := chainB.AppendValidatedBlock(fundingBlock)
	if !ok {
		t.Fatalf(
			"failed to synchronize funding block: %s",
			msg,
		)
	}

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

	serverA := httptest.NewServer(nodeA.Handler())
	defer serverA.Close()

	serverB := httptest.NewServer(nodeB.Handler())
	defer serverB.Close()

	nodeA.mu.Lock()
	nodeA.Peers = []string{serverB.URL}
	nodeA.mu.Unlock()

	tx := ledger.SignTransaction(
		ledger.Transaction{
			Recipient: bob,
			Amount:    10,
		},
		alicePrivate,
	)

	accepted, duplicate := nodeA.acceptTransaction(tx)

	if duplicate {
		t.Fatal("new transaction was treated as duplicate")
	}

	if !accepted {
		t.Fatal("node A should accept transaction")
	}

	// Put the same pending transaction on B.
	// This simulates transaction gossip happening before mining.
	accepted, duplicate = nodeB.acceptTransaction(tx)

	if duplicate || !accepted {
		t.Fatal("node B should accept transaction")
	}

	_, mined := nodeA.minePending("")

	if !mined {
		t.Fatal("node A should mine pending transaction")
	}

	waitForHeight(t, nodeA, 2)
	waitForHeight(t, nodeB, 2)

	nodeA.mu.RLock()
	aHead := nodeA.Chain.Blocks[len(nodeA.Chain.Blocks)-1].Hash
	nodeA.mu.RUnlock()

	nodeB.mu.RLock()
	bHead := nodeB.Chain.Blocks[len(nodeB.Chain.Blocks)-1].Hash
	bPending := len(nodeB.Chain.PendingTransactions)
	nodeB.mu.RUnlock()

	if aHead != bHead {
		t.Fatal("peer did not adopt same mined block")
	}

	if bPending != 0 {
		t.Fatalf(
			"confirmed transaction should leave peer mempool, got %d pending",
			bPending,
		)
	}
}

func TestMinedBlockGossipsAcrossThreeNodes(t *testing.T) {
	alicePublic, alicePrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	bobPublic, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	alice := ledger.AddressFromPublicKey(alicePublic)
	bob := ledger.AddressFromPublicKey(bobPublic)

	chainA := blockchain.NewBlockchain()

	if !chainA.RequestFaucet(alice) {
		t.Fatal("failed to fund Alice")
	}

	chainB := blockchain.NewBlockchain()
	chainC := blockchain.NewBlockchain()

	fundingBlock := chainA.Blocks[1]

	if ok, msg := chainB.AppendValidatedBlock(fundingBlock); !ok {
		t.Fatalf(
			"chain B funding sync failed: %s",
			msg,
		)
	}

	if ok, msg := chainC.AppendValidatedBlock(fundingBlock); !ok {
		t.Fatalf(
			"chain C funding sync failed: %s",
			msg,
		)
	}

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

	nodeC := New(
		"",
		nil,
		chainC,
		keys.NewEmpty("c.json"),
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
			Recipient: bob,
			Amount:    8,
		},
		alicePrivate,
	)

	for _, n := range []*Node{
		nodeA,
		nodeB,
		nodeC,
	} {
		accepted, duplicate := n.acceptTransaction(tx)

		if duplicate || !accepted {
			t.Fatal(
				"all nodes should accept pending transaction",
			)
		}
	}

	if _, mined := nodeA.minePending(""); !mined {
		t.Fatal("node A should mine transaction")
	}

	waitForHeight(t, nodeA, 2)
	waitForHeight(t, nodeB, 2)
	waitForHeight(t, nodeC, 2)

	nodeA.mu.RLock()
	aHash := nodeA.Chain.Blocks[2].Hash
	nodeA.mu.RUnlock()

	nodeB.mu.RLock()
	bHash := nodeB.Chain.Blocks[2].Hash
	nodeB.mu.RUnlock()

	nodeC.mu.RLock()
	cHash := nodeC.Chain.Blocks[2].Hash
	nodeC.mu.RUnlock()

	if aHash != bHash || bHash != cHash {
		t.Fatal(
			"all nodes should converge on the same gossiped block",
		)
	}
}

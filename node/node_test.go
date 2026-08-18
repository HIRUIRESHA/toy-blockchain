package node

import (
	"sync"
	"testing"

	"toy-blockchain/keys"
)

func TestNewNode(t *testing.T) {
	keyStore := keys.NewEmpty("test-keys.json")

	n := New(
		"127.0.0.1:9000",
		[]string{
			"http://127.0.0.1:9001",
			"http://127.0.0.1:9002",
		},
		nil,
		keyStore,
	)

	if n.Addr != "127.0.0.1:9000" {
		t.Errorf("unexpected address: %s", n.Addr)
	}

	if len(n.Peers) != 2 {
		t.Errorf("expected 2 peers, got %d", len(n.Peers))
	}

	if n.Chain == nil {
		t.Fatal("node blockchain is nil")
	}

	if len(n.Chain.Blocks) == 0 {
		t.Fatal("node blockchain has no genesis block")
	}

	if n.seenTransactions == nil {
		t.Fatal("seenTransactions map was not initialized")
	}

	if n.seenBlocks == nil {
		t.Fatal("seenBlocks map was not initialized")
	}
}

func TestTransactionSeenTracking(t *testing.T) {
	keyStore := keys.NewEmpty("test-keys.json")

	n := New(
		"127.0.0.1:9000",
		nil,
		nil,
		keyStore,
	)

	txID := "transaction-123"

	if n.hasSeenTransaction(txID) {
		t.Fatal("new transaction should not already be marked as seen")
	}

	n.markTransactionSeen(txID)

	if !n.hasSeenTransaction(txID) {
		t.Fatal("transaction should be marked as seen")
	}
}

func TestBlockSeenTracking(t *testing.T) {
	keyStore := keys.NewEmpty("test-keys.json")

	n := New(
		"127.0.0.1:9000",
		nil,
		nil,
		keyStore,
	)

	blockHash := "0000abc123"

	if n.hasSeenBlock(blockHash) {
		t.Fatal("new block should not already be marked as seen")
	}

	n.markBlockSeen(blockHash)

	if !n.hasSeenBlock(blockHash) {
		t.Fatal("block should be marked as seen")
	}
}

func TestRememberTransaction(t *testing.T) {
	keyStore := keys.NewEmpty("test-keys.json")

	n := New(
		"127.0.0.1:9000",
		nil,
		nil,
		keyStore,
	)

	txID := "abc123"

	first := n.rememberTransaction(txID)

	if !first {
		t.Fatal("first transaction occurrence should be new")
	}

	second := n.rememberTransaction(txID)

	if second {
		t.Fatal("second transaction occurrence should be detected as duplicate")
	}
}

func TestRememberBlock(t *testing.T) {
	keyStore := keys.NewEmpty("test-keys.json")

	n := New(
		"127.0.0.1:9000",
		nil,
		nil,
		keyStore,
	)

	blockHash := "0000abcdef"

	first := n.rememberBlock(blockHash)

	if !first {
		t.Fatal("first block occurrence should be new")
	}

	second := n.rememberBlock(blockHash)

	if second {
		t.Fatal("second block occurrence should be detected as duplicate")
	}
}

func TestRememberTransactionConcurrent(t *testing.T) {
	keyStore := keys.NewEmpty("test-keys.json")

	n := New(
		"127.0.0.1:9000",
		nil,
		nil,
		keyStore,
	)

	const workers = 100

	var wg sync.WaitGroup
	var resultMu sync.Mutex

	newCount := 0

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if n.rememberTransaction("same-transaction") {
				resultMu.Lock()
				newCount++
				resultMu.Unlock()
			}
		}()
	}

	wg.Wait()

	if newCount != 1 {
		t.Fatalf(
			"expected exactly one goroutine to see transaction as new, got %d",
			newCount,
		)
	}
}

package storage

import (
	"path/filepath"
	"testing"

	"toy-blockchain/blockchain"
	"toy-blockchain/ledger"
)

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chain.json")

	bc := blockchain.NewBlockchain()
	bc.AddBlock([]ledger.Transaction{{Sender: "SYSTEM", Recipient: "Alice", Amount: 50}})
	bc.AddTransaction(ledger.Transaction{Sender: "Alice", Recipient: "Bob", Amount: 10})

	if err := Save(bc, path); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(loaded.Blocks) != len(bc.Blocks) {
		t.Errorf("expected %d blocks after reload, got %d", len(bc.Blocks), len(loaded.Blocks))
	}
	if len(loaded.PendingTransactions) != len(bc.PendingTransactions) {
		t.Errorf("expected %d pending transactions after reload, got %d", len(bc.PendingTransactions), len(loaded.PendingTransactions))
	}
	if !loaded.IsValid() {
		t.Error("reloaded chain should still validate")
	}
	if loaded.GetBalance("Alice") != bc.GetBalance("Alice") {
		t.Error("reloaded chain should preserve balances")
	}
}

func TestExists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chain.json")
	if Exists(path) {
		t.Error("file should not exist yet")
	}

	bc := blockchain.NewBlockchain()
	if err := Save(bc, path); err != nil {
		t.Fatal(err)
	}
	if !Exists(path) {
		t.Error("file should exist after Save")
	}
}

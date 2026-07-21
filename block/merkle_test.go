package block

import (
	"testing"

	"toy-blockchain/ledger"
)

func TestMerkleRootDeterministic(t *testing.T) {
	txs := []ledger.Transaction{
		{Sender: "Alice", Recipient: "Bob", Amount: 10},
		{Sender: "Bob", Recipient: "Carol", Amount: 5},
	}

	r1 := CalculateMerkleRoot(txs)
	r2 := CalculateMerkleRoot(txs)

	if r1 != r2 {
		t.Error("merkle root should be deterministic for the same transactions")
	}
	if r1 == "" {
		t.Error("merkle root should not be empty")
	}
}

func TestMerkleRootChangesWithTransactionData(t *testing.T) {
	txs1 := []ledger.Transaction{{Sender: "Alice", Recipient: "Bob", Amount: 10}}
	txs2 := []ledger.Transaction{{Sender: "Alice", Recipient: "Bob", Amount: 999}}

	if CalculateMerkleRoot(txs1) == CalculateMerkleRoot(txs2) {
		t.Error("changing a transaction amount should change the merkle root")
	}
}

func TestMerkleRootEmptyIsDeterministic(t *testing.T) {
	r1 := CalculateMerkleRoot([]ledger.Transaction{})
	r2 := CalculateMerkleRoot(nil)

	if r1 != r2 || r1 == "" {
		t.Error("empty transaction list should hash to a fixed, non-empty root")
	}
}

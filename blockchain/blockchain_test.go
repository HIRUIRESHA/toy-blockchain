package blockchain

import (
	"testing"

	"toy-blockchain/ledger"
)

func TestBlockchainCreation(t *testing.T) {

	bc := NewBlockchain()

	if len(bc.Blocks) != 1 {
		t.Error("Blockchain should start with genesis block")
	}

}

func TestGenesisIsDeterministic(t *testing.T) {
	a := NewBlockchain()
	b := NewBlockchain()

	if a.Blocks[0].Hash != b.Blocks[0].Hash {
		t.Error("genesis block should be identical (and deterministic) across chains")
	}
}

func TestAddBlock(t *testing.T) {

	bc := NewBlockchain()

	bc.AddBlock([]ledger.Transaction{
		{Sender: "SYSTEM", Recipient: "Alice", Amount: 100},
	})

	tx := ledger.Transaction{
		Sender:    "Alice",
		Recipient: "Bob",
		Amount:    100,
	}

	bc.AddBlock([]ledger.Transaction{tx})

	if len(bc.Blocks) != 3 {
		t.Error("Block was not added")
	}

	if !bc.IsValid() {
		t.Error("Blockchain should be valid")
	}
}

func TestMineTransactionsPaysReward(t *testing.T) {
	bc := NewBlockchain()

	bc.MineTransactions("Miner1")

	if bc.GetBalance("Miner1") != MiningReward {
		t.Errorf("expected miner reward of %d, got %d", MiningReward, bc.GetBalance("Miner1"))
	}

	if len(bc.PendingTransactions) != 0 {
		t.Error("pending pool should be cleared after mining")
	}
}
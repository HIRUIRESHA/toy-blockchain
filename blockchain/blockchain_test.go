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

	bc.RequestFaucet("Alice")
	bc.AddTransaction(ledger.Transaction{Sender: "Alice", Recipient: "Bob", Amount: 10})

	bc.MineTransactions("Miner1")

	if bc.GetBalance("Miner1") != MiningReward {
		t.Errorf("expected miner reward of %d, got %d", MiningReward, bc.GetBalance("Miner1"))
	}

	if len(bc.PendingTransactions) != 0 {
		t.Error("pending pool should be cleared after mining")
	}
}

func TestMiningRewardRequiresPendingTransactions(t *testing.T) {
	bc := NewBlockchain()
	blocksBefore := len(bc.Blocks)

	bc.MineTransactions("Miner1")
	bc.MineTransactions("Miner1")
	bc.MineTransactions("Miner1")

	if len(bc.Blocks) != blocksBefore {
		t.Error("mining with an empty pending pool should not add any blocks")
	}

	if bc.GetBalance("Miner1") != 0 {
		t.Errorf("Miner1 should have no balance from empty-pool mining, got %d", bc.GetBalance("Miner1"))
	}
}

func TestFaucetGrantedOnce(t *testing.T) {
	bc := NewBlockchain()

	first := bc.RequestFaucet("Alice")
	if !first {
		t.Fatal("first faucet request for a brand-new account should succeed")
	}

	second := bc.RequestFaucet("Alice")
	if second {
		t.Error("a second faucet request for the same account should be rejected")
	}

	if bc.GetBalance("Alice") != FaucetAmount {
		t.Errorf("expected balance %d after one faucet grant, got %d", FaucetAmount, bc.GetBalance("Alice"))
	}
}

func TestFaucetRejectsSystemAndEmpty(t *testing.T) {
	bc := NewBlockchain()

	if bc.RequestFaucet("SYSTEM") {
		t.Error("faucet should never pay out to SYSTEM")
	}

	if bc.RequestFaucet("") {
		t.Error("faucet should reject an empty account name")
	}
}

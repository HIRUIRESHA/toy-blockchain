package blockchain

import (
	"testing"

	"toy-blockchain/ledger"
)

func TestTamperDetection(t *testing.T) {
	bc := NewBlockchain()
	bc.MineTransactions("Alice") // block 1: Alice gets 50
	bc.AddTransaction(ledger.Transaction{Sender: "Alice", Recipient: "Bob", Amount: 20})
	bc.MineTransactions("") // block 2: Alice -> Bob 20, no reward

	if valid, _ := bc.IsValidVerbose(); !valid {
		t.Fatal("chain should be valid before tampering")
	}

	// Tamper with the confirmed transaction directly, bypassing mining.
	bc.Blocks[2].Transactions[0].Amount = 999

	valid, index := bc.IsValidVerbose()
	if valid {
		t.Error("tampered chain should be invalid")
	}
	if index != 2 {
		t.Errorf("expected failing block index 2, got %d", index)
	}
}


func TestDoubleSpendRejectedFromPendingPool(t *testing.T) {
	bc := NewBlockchain()
	bc.MineTransactions("Alice") // Alice: 50

	first := bc.AddTransaction(ledger.Transaction{Sender: "Alice", Recipient: "Bob", Amount: 40})
	if !first {
		t.Fatal("first 40-coin spend should succeed, Alice has 50")
	}

	second := bc.AddTransaction(ledger.Transaction{Sender: "Alice", Recipient: "Carol", Amount: 40})
	if second {
		t.Error("second 40-coin spend should be rejected: only 10 coins available after the first pending spend")
	}

	if bc.GetAvailableBalance("Alice") != 10 {
		t.Errorf("expected available balance 10, got %d", bc.GetAvailableBalance("Alice"))
	}
}


func TestBalanceReplayCatchesNegativeBalance(t *testing.T) {
	bc := NewBlockchain()
	bc.AddBlock([]ledger.Transaction{{Sender: "SYSTEM", Recipient: "Alice", Amount: 50}})
	bc.AddBlock([]ledger.Transaction{{Sender: "Alice", Recipient: "Bob", Amount: 40}})
	bc.AddBlock([]ledger.Transaction{{Sender: "Alice", Recipient: "Carol", Amount: 40}})

	valid, _ := bc.IsValidVerbose()
	if valid {
		t.Error("a chain that drives Alice's balance negative should be invalid")
	}
}

func TestGenesisTamperDetected(t *testing.T) {
	bc := NewBlockchain()
	bc.Blocks[0].PreviousHash = "tampered"

	valid, index := bc.IsValidVerbose()
	if valid {
		t.Error("chain with a tampered genesis block should be invalid")
	}
	if index != 0 {
		t.Errorf("expected failing block index 0 for genesis tampering, got %d", index)
	}
}

package blockchain

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"toy-blockchain/ledger"
)

func TestTamperDetection(t *testing.T) {
	bc := NewBlockchain()

	// Generate Alice's key.
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	// Create Alice's blockchain address from her public key.
	pub := priv.Public().(ed25519.PublicKey)
	alice := ledger.AddressFromPublicKey(pub)

	// Give Alice starter funds.
	if !bc.RequestFaucet(alice) {
		t.Fatal("faucet request should succeed")
	}

	// Create a signed transaction.
	tx := ledger.SignTransaction(ledger.Transaction{
		Recipient: "Bob",
		Amount:    20,
	}, priv)

	if !bc.AddTransaction(tx) {
		t.Fatal("signed transaction should be accepted")
	}

	// Mine the transaction.
	_, _ = bc.MineTransactions("")
	if len(bc.Blocks) != 3 {
		t.Fatalf("expected 3 blocks, got %d", len(bc.Blocks))
	}

	if valid, _ := bc.IsValidVerbose(); !valid {
		t.Fatal("chain should be valid before tampering")
	}

	// Tamper with the signed transaction.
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

	// Generate Alice's key.
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	pub := priv.Public().(ed25519.PublicKey)
	alice := ledger.AddressFromPublicKey(pub)

	// Give Alice 50 coins.
	if !bc.RequestFaucet(alice) {
		t.Fatal("faucet request should succeed")
	}

	// First transaction: Alice -> Bob, 40.
	first := ledger.SignTransaction(ledger.Transaction{
		Recipient: "Bob",
		Amount:    40,
	}, priv)

	if !bc.AddTransaction(first) {
		t.Fatal("first 40-coin spend should succeed, Alice has 50")
	}

	// Second transaction: Alice -> Carol, another 40.
	second := ledger.SignTransaction(ledger.Transaction{
		Recipient: "Carol",
		Amount:    40,
	}, priv)

	if bc.AddTransaction(second) {
		t.Error("second 40-coin spend should be rejected: only 10 coins remain")
	}

	if bc.GetAvailableBalance(alice) != 10 {
		t.Errorf("expected available balance 10, got %d",
			bc.GetAvailableBalance(alice))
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

func TestSignedTransactionTamperDetected(t *testing.T) {
	bc := NewBlockchain()

	// Generate Alice's key.
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	pub := priv.Public().(ed25519.PublicKey)
	alice := ledger.AddressFromPublicKey(pub)

	// Give Alice 100 coins.
	bc.AddBlock([]ledger.Transaction{
		{
			Sender:    "SYSTEM",
			Recipient: alice,
			Amount:    100,
		},
	})

	// Create a signed transaction from Alice.
	tx := ledger.SignTransaction(ledger.Transaction{
		Recipient: "Bob",
		Amount:    20,
	}, priv)

	bc.AddBlock([]ledger.Transaction{tx})

	if valid, _ := bc.IsValidVerbose(); !valid {
		t.Fatal("chain with a validly signed transaction should be valid")
	}

	// Tamper with the amount.
	bc.Blocks[2].Transactions[0].Amount = 999999

	valid, _ := bc.IsValidVerbose()

	if valid {
		t.Error("tampering with a signed transaction should invalidate the chain")
	}
}

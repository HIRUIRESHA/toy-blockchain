package blockchain

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"toy-blockchain/ledger"
)

func TestResolveForkAdoptsLongerValidChain(t *testing.T) {
	bc := NewBlockchain()

	// Generate Alice's key.
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	alice := ledger.AddressFromPublicKey(
		priv.Public().(ed25519.PublicKey),
	)

	// Current chain has 2 blocks.
	bc.AddBlock([]ledger.Transaction{
		{
			Sender:    "SYSTEM",
			Recipient: alice,
			Amount:    50,
		},
	})

	// Candidate chain has 3 blocks.
	candidate := NewBlockchain()

	candidate.AddBlock([]ledger.Transaction{
		{
			Sender:    "SYSTEM",
			Recipient: alice,
			Amount:    50,
		},
	})

	tx := ledger.SignTransaction(ledger.Transaction{
		Recipient: "Bob",
		Amount:    10,
	}, priv)

	candidate.AddBlock([]ledger.Transaction{tx})

	ok, msg := bc.ResolveFork(candidate)

	if !ok {
		t.Fatalf("longer valid candidate chain should be adopted: %s", msg)
	}

	if len(bc.Blocks) != 3 {
		t.Errorf(
			"expected chain to grow to 3 blocks after adopting fork, got %d",
			len(bc.Blocks),
		)
	}
}

func TestResolveForkRejectsShorterChain(t *testing.T) {
	bc := NewBlockchain()
	bc.AddBlock([]ledger.Transaction{{Sender: "SYSTEM", Recipient: "Alice", Amount: 50}})
	bc.AddBlock([]ledger.Transaction{{Sender: "Alice", Recipient: "Bob", Amount: 10}})

	shorter := NewBlockchain()

	ok, _ := bc.ResolveFork(shorter)
	if ok {
		t.Error("a shorter (or equal-length) candidate chain should never be adopted")
	}
	if len(bc.Blocks) != 3 {
		t.Error("original chain should be untouched after a rejected fork")
	}
}

func TestResolveForkRejectsInvalidChain(t *testing.T) {
	bc := NewBlockchain()
	bc.AddBlock([]ledger.Transaction{{Sender: "SYSTEM", Recipient: "Alice", Amount: 50}})

	candidate := NewBlockchain()
	candidate.AddBlock([]ledger.Transaction{{Sender: "SYSTEM", Recipient: "Alice", Amount: 50}})
	candidate.AddBlock([]ledger.Transaction{{Sender: "Alice", Recipient: "Bob", Amount: 10}})
	candidate.Blocks[1].Transactions[0].Amount = 999999 // tamper -> invalid

	ok, _ := bc.ResolveFork(candidate)
	if ok {
		t.Error("an invalid candidate chain should never be adopted, even if longer")
	}
}

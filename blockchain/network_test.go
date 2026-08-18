package blockchain

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"toy-blockchain/ledger"
)

func TestAppendValidatedBlock(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	alice := ledger.AddressFromPublicKey(pub)

	source := NewBlockchain()
	target := NewBlockchain()

	if !source.RequestFaucet(alice) {
		t.Fatal("failed to fund source account")
	}

	fundingBlock := source.Blocks[len(source.Blocks)-1]

	ok, msg := target.AppendValidatedBlock(fundingBlock)
	if !ok {
		t.Fatalf("expected valid block to be appended: %s", msg)
	}

	if len(target.Blocks) != 2 {
		t.Fatalf(
			"expected target chain to contain 2 blocks, got %d",
			len(target.Blocks),
		)
	}
}

func TestAppendValidatedBlockRejectsWrongPreviousHash(t *testing.T) {
	source := NewBlockchain()
	target := NewBlockchain()

	source.AddBlock([]ledger.Transaction{
		{
			Sender:    "SYSTEM",
			Recipient: "alice",
			Amount:    50,
		},
	})

	incoming := source.Blocks[len(source.Blocks)-1]
	incoming.PreviousHash = "wrong-hash"

	ok, _ := target.AppendValidatedBlock(incoming)

	if ok {
		t.Fatal("block with wrong previous hash should be rejected")
	}

	if len(target.Blocks) != 1 {
		t.Fatal("rejected block must not change target chain")
	}
}

func TestAppendValidatedBlockRejectsTamperedBlock(t *testing.T) {
	source := NewBlockchain()
	target := NewBlockchain()

	source.AddBlock([]ledger.Transaction{
		{
			Sender:    "SYSTEM",
			Recipient: "alice",
			Amount:    50,
		},
	})

	incoming := source.Blocks[len(source.Blocks)-1]

	incoming.Transactions[0].Amount = 999999

	ok, _ := target.AppendValidatedBlock(incoming)

	if ok {
		t.Fatal("tampered block should be rejected")
	}

	if len(target.Blocks) != 1 {
		t.Fatal("tampered block must not modify target chain")
	}
}

func TestAppendValidatedBlockRemovesConfirmedTransactions(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	alice := ledger.AddressFromPublicKey(pub)

	source := NewBlockchain()
	target := NewBlockchain()

	if !source.RequestFaucet(alice) {
		t.Fatal("failed to fund source")
	}

	fundingBlock := source.Blocks[1]

	ok, msg := target.AppendValidatedBlock(fundingBlock)
	if !ok {
		t.Fatalf("target should accept funding block: %s", msg)
	}

	tx := ledger.SignTransaction(
		ledger.Transaction{
			Recipient: "bob",
			Amount:    10,
		},
		priv,
	)

	if !source.AddTransaction(tx) {
		t.Fatal("source should accept transaction")
	}

	if !target.AddTransaction(tx) {
		t.Fatal("target should accept transaction into mempool")
	}

	source.MineTransactions("")

	minedBlock := source.Blocks[len(source.Blocks)-1]

	ok, msg = target.AppendValidatedBlock(minedBlock)
	if !ok {
		t.Fatalf("target should accept mined block: %s", msg)
	}

	if len(target.PendingTransactions) != 0 {
		t.Fatalf(
			"expected confirmed transaction to be removed from mempool, got %d",
			len(target.PendingTransactions),
		)
	}
}

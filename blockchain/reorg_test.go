package blockchain

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"toy-blockchain/ledger"
)

func TestReorgReturnsOrphanedTransactionToPending(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	alice := ledger.AddressFromPublicKey(pub)

	base := NewBlockchain()

	if !base.RequestFaucet(alice) {
		t.Fatal("failed to fund Alice")
	}

	current := base.Clone()
	candidate := base.Clone()

	orphanTx := ledger.SignTransaction(
		ledger.Transaction{
			Recipient: "bob",
			Amount:    10,
		},
		priv,
	)

	if !current.AddTransaction(orphanTx) {
		t.Fatal("current chain should accept orphan transaction")
	}

	_, mined := current.MineTransactions("")
	if !mined {
		t.Fatal("current branch should mine transaction")
	}

	candidate.AddBlock([]ledger.Transaction{
		{
			Sender:    "SYSTEM",
			Recipient: "miner-a",
			Amount:    1,
		},
	})

	candidate.AddBlock([]ledger.Transaction{
		{
			Sender:    "SYSTEM",
			Recipient: "miner-b",
			Amount:    1,
		},
	})

	ok, msg := current.ResolveFork(candidate)

	if !ok {
		t.Fatalf(
			"expected longer candidate to win: %s",
			msg,
		)
	}

	if len(current.PendingTransactions) != 1 {
		t.Fatalf(
			"expected orphaned transaction to return to pending pool, got %d",
			len(current.PendingTransactions),
		)
	}

	if ledger.TransactionID(current.PendingTransactions[0]) !=
		ledger.TransactionID(orphanTx) {

		t.Fatal(
			"wrong transaction returned to pending pool",
		)
	}
}

package ledger

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func TestTransactionIDIsDeterministic(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	tx := Transaction{
		Recipient: "bob",
		Amount:    25,
	}

	tx = SignTransaction(tx, privateKey)

	id1 := TransactionID(tx)
	id2 := TransactionID(tx)

	if id1 == "" {
		t.Fatal("transaction ID should not be empty")
	}

	if id1 != id2 {
		t.Fatalf(
			"same transaction should produce same ID: %s != %s",
			id1,
			id2,
		)
	}

	expectedSender := AddressFromPublicKey(publicKey)

	if tx.Sender != expectedSender {
		t.Fatal("signed transaction sender was not derived from public key")
	}
}

func TestTransactionIDChangesWhenTransactionChanges(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	tx1 := Transaction{
		Recipient: "bob",
		Amount:    25,
	}

	tx1 = SignTransaction(tx1, privateKey)

	tx2 := tx1
	tx2.Amount = 30

	id1 := TransactionID(tx1)
	id2 := TransactionID(tx2)

	if id1 == id2 {
		t.Fatal("different transactions should have different IDs")
	}
}

func TestTransactionIDChangesForDifferentRecipient(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	tx1 := Transaction{
		Recipient: "bob",
		Amount:    25,
	}

	tx1 = SignTransaction(tx1, privateKey)

	tx2 := Transaction{
		Recipient: "charlie",
		Amount:    25,
	}

	tx2 = SignTransaction(tx2, privateKey)

	if TransactionID(tx1) == TransactionID(tx2) {
		t.Fatal("transactions with different recipients should have different IDs")
	}
}

func TestTransactionIDHasSHA256Length(t *testing.T) {
	tx := Transaction{
		Sender:    "SYSTEM",
		Recipient: "alice",
		Amount:    50,
	}

	id := TransactionID(tx)

	if len(id) != 64 {
		t.Fatalf(
			"expected SHA-256 transaction ID length 64, got %d",
			len(id),
		)
	}
}

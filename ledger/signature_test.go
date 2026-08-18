package ledger

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"testing"
)

func TestAddressDerivedFromPublicKey(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	addr1 := AddressFromPublicKey(pub)
	addr2 := AddressFromPublicKey(pub)

	if addr1 != addr2 {
		t.Fatal("same public key produced different addresses")
	}

	if addr1 == "" {
		t.Fatal("address is empty")
	}
}

func TestUnsignedTransactionRejected(t *testing.T) {
	tx := Transaction{
		Sender:    "Alice",
		Recipient: "Bob",
		Amount:    10,
	}

	if VerifySignature(tx) {
		t.Fatal("unsigned transaction was accepted")
	}
}

func TestSystemTransactionNeedsNoSignature(t *testing.T) {
	tx := Transaction{Sender: "SYSTEM", Recipient: "Alice", Amount: 50}
	if !VerifySignature(tx) {
		t.Error("SYSTEM transactions should never require a signature")
	}
}

func TestSignedTransactionVerifies(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_ = pub

	tx := Transaction{Sender: "Alice", Recipient: "Bob", Amount: 10}
	signed := SignTransaction(tx, priv)

	if !VerifySignature(signed) {
		t.Error("a correctly signed transaction should verify")
	}
}

func TestTamperedSignedTransactionFailsVerification(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	tx := Transaction{Sender: "Alice", Recipient: "Bob", Amount: 10}
	signed := SignTransaction(tx, priv)

	signed.Amount = 9999 // tamper after signing

	if VerifySignature(signed) {
		t.Error("a tampered signed transaction should fail verification")
	}
}

func TestSignatureFromWrongKeyFails(t *testing.T) {
	_, privA, _ := ed25519.GenerateKey(rand.Reader)
	pubB, _, _ := ed25519.GenerateKey(rand.Reader)

	tx := Transaction{Sender: "Alice", Recipient: "Bob", Amount: 10}
	signed := SignTransaction(tx, privA)

	// swap in an unrelated public key
	signed.PublicKey = hex.EncodeToString(pubB)

	if VerifySignature(signed) {
		t.Error("a signature checked against the wrong public key should fail")
	}
}

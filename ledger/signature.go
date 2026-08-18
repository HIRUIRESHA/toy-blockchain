package ledger

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func AddressFromPublicKey(pub ed25519.PublicKey) string {
	hash := sha256.Sum256(pub)
	return hex.EncodeToString(hash[:])
}

func signingMessage(tx Transaction) []byte {
	return []byte(fmt.Sprintf("%s|%s|%d", tx.Sender, tx.Recipient, tx.Amount))
}

func SignTransaction(tx Transaction, priv ed25519.PrivateKey) Transaction {
	pub := priv.Public().(ed25519.PublicKey)

	tx.Sender = AddressFromPublicKey(pub)
	tx.PublicKey = hex.EncodeToString(pub)

	sig := ed25519.Sign(priv, signingMessage(tx))
	tx.Signature = hex.EncodeToString(sig)

	return tx
}

func VerifySignature(tx Transaction) bool {
	if tx.Sender == "SYSTEM" {
		return true
	}

	if tx.PublicKey == "" || tx.Signature == "" {
		return false
	}

	pubBytes, err := hex.DecodeString(tx.PublicKey)
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		return false
	}

	sigBytes, err := hex.DecodeString(tx.Signature)
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		return false
	}

	pub := ed25519.PublicKey(pubBytes)

	expectedSender := AddressFromPublicKey(pub)

	if tx.Sender != expectedSender {
		return false
	}

	return ed25519.Verify(
		pub,
		signingMessage(tx),
		sigBytes,
	)
}

package ledger

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
)

func signingMessage(tx Transaction) []byte {
	return []byte(fmt.Sprintf("%s|%s|%d", tx.Sender, tx.Recipient, tx.Amount))
}

func SignTransaction(tx Transaction, priv ed25519.PrivateKey) Transaction {
	sig := ed25519.Sign(priv, signingMessage(tx))
	tx.Signature = hex.EncodeToString(sig)
	tx.PublicKey = hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	return tx
}

func VerifySignature(tx Transaction) bool {
	if tx.Sender == "SYSTEM" {
		return true
	}
	if tx.PublicKey == "" && tx.Signature == "" {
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
	if err != nil {
		return false
	}

	return ed25519.Verify(ed25519.PublicKey(pubBytes), signingMessage(tx), sigBytes)
}

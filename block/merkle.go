package block

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"toy-blockchain/ledger"
)

func hashTransaction(tx ledger.Transaction) string {
	data := fmt.Sprintf("%s|%s|%d|%s|%s", tx.Sender, tx.Recipient, tx.Amount, tx.PublicKey, tx.Signature)
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:])
}

func CalculateMerkleRoot(txs []ledger.Transaction) string {
	if len(txs) == 0 {
		h := sha256.Sum256([]byte(""))
		return hex.EncodeToString(h[:])
	}

	layer := make([]string, len(txs))
	for i, tx := range txs {
		layer[i] = hashTransaction(tx)
	}

	for len(layer) > 1 {
		var next []string
		for i := 0; i < len(layer); i += 2 {
			left := layer[i]
			right := left // duplicate last node if the layer is odd-sized
			if i+1 < len(layer) {
				right = layer[i+1]
			}
			h := sha256.Sum256([]byte(left + right))
			next = append(next, hex.EncodeToString(h[:]))
		}
		layer = next
	}

	return layer[0]
}

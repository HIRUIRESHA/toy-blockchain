package ledger

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// TransactionID returns a deterministic SHA-256 identifier
// for a transaction.
//
// Every node that receives the same signed transaction will
// calculate the same ID. The ID is used for gossip de-duplication.
func TransactionID(tx Transaction) string {
	data := fmt.Sprintf(
		"%s|%s|%d|%s|%s",
		tx.Sender,
		tx.Recipient,
		tx.Amount,
		tx.PublicKey,
		tx.Signature,
	)

	hash := sha256.Sum256([]byte(data))

	return hex.EncodeToString(hash[:])
}

package ledger

import (
	"encoding/hex"
)

func IsValidAddress(address string) bool {
	if len(address) != 64 {
		return false
	}

	_, err := hex.DecodeString(address)
	return err == nil
}

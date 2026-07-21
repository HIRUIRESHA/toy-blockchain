package block

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func CalculateHash(block Block) string {
	data := fmt.Sprintf("%d|%d|%s|%s|%d|%d",
		block.Index,
		block.Timestamp,
		block.MerkleRoot,
		block.PreviousHash,
		block.Nonce,
		block.Difficulty,
	)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

package block

import (
	"toy-blockchain/ledger"
)

type Block struct {
	Index        int
	Timestamp    int64
	Transactions []ledger.Transaction
	MerkleRoot   string
	PreviousHash string
	Hash         string // generated using SHA256
	Nonce        int
	Difficulty   int
}

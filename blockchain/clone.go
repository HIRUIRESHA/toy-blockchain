package blockchain

import (
	"toy-blockchain/block"
	"toy-blockchain/ledger"
)

func (bc *Blockchain) Clone() *Blockchain {
	blocks := make([]block.Block, len(bc.Blocks))

	for i, blk := range bc.Blocks {
		transactions := append(
			[]ledger.Transaction{},
			blk.Transactions...,
		)

		blk.Transactions = transactions
		blocks[i] = blk
	}

	pending := append(
		[]ledger.Transaction{},
		bc.PendingTransactions...,
	)

	return &Blockchain{
		Blocks:              blocks,
		PendingTransactions: pending,
	}
}

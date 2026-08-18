package blockchain

import (
	"fmt"

	"toy-blockchain/block"
	"toy-blockchain/ledger"
)

func (bc *Blockchain) CanAppendBlock(incoming block.Block) (bool, string) {
	if len(bc.Blocks) == 0 {
		return false, "current blockchain has no genesis block"
	}

	last := bc.Blocks[len(bc.Blocks)-1]

	if incoming.Index != last.Index+1 {
		return false, fmt.Sprintf(
			"unexpected block index: expected %d, got %d",
			last.Index+1,
			incoming.Index,
		)
	}

	if incoming.PreviousHash != last.Hash {
		return false, "incoming block does not extend current head"
	}

	candidate := bc.Clone()
	candidate.Blocks = append(candidate.Blocks, incoming)

	valid, failingIndex := candidate.IsValidVerbose()

	if !valid {
		return false, fmt.Sprintf(
			"incoming block makes chain invalid at block %d",
			failingIndex,
		)
	}

	return true, "block is valid"
}

func (bc *Blockchain) AppendValidatedBlock(
	incoming block.Block,
) (bool, string) {
	ok, msg := bc.CanAppendBlock(incoming)

	if !ok {
		return false, msg
	}

	bc.Blocks = append(bc.Blocks, incoming)

	bc.removeConfirmedTransactions(
		incoming.Transactions,
	)

	return true, "block appended"
}

func (bc *Blockchain) removeConfirmedTransactions(
	confirmed []ledger.Transaction,
) {
	if len(bc.PendingTransactions) == 0 {
		return
	}

	confirmedIDs := make(map[string]struct{})

	for _, tx := range confirmed {
		if tx.Sender == "SYSTEM" {
			continue
		}

		confirmedIDs[ledger.TransactionID(tx)] = struct{}{}
	}

	remaining := make(
		[]ledger.Transaction,
		0,
		len(bc.PendingTransactions),
	)

	for _, tx := range bc.PendingTransactions {
		id := ledger.TransactionID(tx)

		if _, exists := confirmedIDs[id]; exists {
			continue
		}

		remaining = append(remaining, tx)
	}

	bc.PendingTransactions = remaining
}

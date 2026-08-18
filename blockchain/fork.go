package blockchain

import (
	"fmt"

	"toy-blockchain/ledger"
)

func (bc *Blockchain) ResolveFork(
	candidate *Blockchain,
) (bool, string) {
	if candidate == nil {
		return false, "candidate chain is nil"
	}

	if len(candidate.Blocks) <= len(bc.Blocks) {
		return false, "candidate chain is not longer"
	}

	valid, index := candidate.IsValidVerbose()
	if !valid {
		return false, fmt.Sprintf(
			"candidate chain is invalid at block %d",
			index,
		)
	}

	commonIndex := commonAncestorIndex(
		bc,
		candidate,
	)

	if commonIndex < 0 {
		return false, "candidate chain has no common genesis"
	}

	orphaned :=
		collectOrphanedTransactions(
			bc,
			commonIndex,
		)

	oldPending := append(
		[]ledger.Transaction{},
		bc.PendingTransactions...,
	)

	newChain := candidate.Clone()
	newChain.PendingTransactions =
		[]ledger.Transaction{}

	confirmedIDs :=
		transactionIDsInChain(newChain)

	bc.Blocks = newChain.Blocks
	bc.PendingTransactions =
		[]ledger.Transaction{}

	reconsider := append(
		oldPending,
		orphaned...,
	)

	seen := make(map[string]struct{})

	for _, tx := range reconsider {
		if tx.Sender == "SYSTEM" {
			continue
		}

		id := ledger.TransactionID(tx)

		if _, confirmed :=
			confirmedIDs[id]; confirmed {
			continue
		}

		if _, duplicate :=
			seen[id]; duplicate {
			continue
		}

		seen[id] = struct{}{}

		if bc.AddTransaction(tx) {
			continue
		}
	}

	return true, fmt.Sprintf(
		"reorganized to longer valid chain (%d blocks), reconsidered %d transactions",
		len(bc.Blocks),
		len(reconsider),
	)
}

package blockchain

import "toy-blockchain/ledger"

func commonAncestorIndex(
	current *Blockchain,
	candidate *Blockchain,
) int {
	limit := len(current.Blocks)

	if len(candidate.Blocks) < limit {
		limit = len(candidate.Blocks)
	}

	lastCommon := -1

	for i := 0; i < limit; i++ {
		if current.Blocks[i].Hash != candidate.Blocks[i].Hash {
			break
		}

		lastCommon = i
	}

	return lastCommon
}

func collectOrphanedTransactions(
	current *Blockchain,
	commonIndex int,
) []ledger.Transaction {
	var orphaned []ledger.Transaction

	for i := commonIndex + 1; i < len(current.Blocks); i++ {
		for _, tx := range current.Blocks[i].Transactions {
			if tx.Sender == "SYSTEM" {
				continue
			}

			orphaned = append(orphaned, tx)
		}
	}

	return orphaned
}

func transactionIDsInChain(
	bc *Blockchain,
) map[string]struct{} {
	ids := make(map[string]struct{})

	for _, blk := range bc.Blocks {
		for _, tx := range blk.Transactions {
			if tx.Sender == "SYSTEM" {
				continue
			}

			ids[ledger.TransactionID(tx)] = struct{}{}
		}
	}

	return ids
}


package blockchain

import "fmt"

func (bc *Blockchain) ResolveFork(candidate *Blockchain) (bool, string) {
	if candidate == nil {
		return false, "candidate chain is nil"
	}

	if len(candidate.Blocks) <= len(bc.Blocks) {
		return false, fmt.Sprintf(
			"candidate chain (%d blocks) is not longer than current chain (%d blocks)",
			len(candidate.Blocks),
			len(bc.Blocks),
		)
	}

	valid, idx := candidate.IsValidVerbose()

	if !valid {
		if idx >= 0 {
			return false, fmt.Sprintf(
				"candidate chain is invalid at block %d",
				idx,
			)
		}

		return false, "candidate chain is invalid: balance replay failed"
	}

	bc.Blocks = candidate.Blocks

	return true, fmt.Sprintf(
		"replaced current chain with longer valid candidate (%d blocks)",
		len(candidate.Blocks),
	)
}

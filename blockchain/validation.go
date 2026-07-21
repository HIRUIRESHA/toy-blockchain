package blockchain

import (
	"toy-blockchain/block"
	"toy-blockchain/ledger"
)

func (bc *Blockchain) IsValid() bool {
	valid, _ := bc.IsValidVerbose()
	return valid
}

func (bc *Blockchain) IsValidVerbose() (bool, int) {

	if len(bc.Blocks) == 0 {
		return false, -1
	}

	// 1. Genesis block must match the fixed, canonical genesis exactly.
	expectedGenesis := NewGenesisBlock()
	genesis := bc.Blocks[0]
	if genesis.Hash != expectedGenesis.Hash ||
		genesis.PreviousHash != expectedGenesis.PreviousHash ||
		genesis.Timestamp != expectedGenesis.Timestamp ||
		genesis.Nonce != expectedGenesis.Nonce ||
		len(genesis.Transactions) != 0 {
		return false, 0
	}

	for i := 1; i < len(bc.Blocks); i++ {

		current := bc.Blocks[i]
		previous := bc.Blocks[i-1]

		// 2. Merkle root must match the block's actual transactions -- this
		if current.MerkleRoot != block.CalculateMerkleRoot(current.Transactions) {
			return false, i
		}

		// 3. Hash correctness.
		if current.Hash != block.CalculateHash(current) {
			return false, i
		}

		// 4. Previous hash link.
		if current.PreviousHash != previous.Hash {
			return false, i
		}

		// 5. Difficulty must match what the retargeting rule expects at this
		if current.Difficulty != nextDifficulty(bc.Blocks[:i]) {
			return false, i
		}

		// 6. Proof of work: reuses the exact same rule the miner used,
		if !block.IsValidHashAtDifficulty(current.Hash, current.Difficulty) {
			return false, i
		}

		// 7. Timestamp ordering: chain must move forward in time.
		if current.Timestamp < previous.Timestamp {
			return false, i
		}

		// 8. Any transaction that carries a signature must have a valid one.
		for _, tx := range current.Transactions {
			if !ledger.VerifySignature(tx) {
				return false, i
			}
		}
	}

	// 9. Balance replay across the whole chain.
	if !bc.replayBalancesValid() {
		return false, -1
	}

	return true, -1
}

func (bc *Blockchain) replayBalancesValid() bool {

	balances := map[string]int{}

	for _, blk := range bc.Blocks {
		for _, tx := range blk.Transactions {

			if tx.Sender != "SYSTEM" {
				balances[tx.Sender] -= tx.Amount
				if balances[tx.Sender] < 0 {
					return false
				}
			}

			balances[tx.Recipient] += tx.Amount
		}
	}

	return true
}

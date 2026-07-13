package blockchain

import "toy-blockchain/block"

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

		// 2. Hash correctness.
		if current.Hash != block.CalculateHash(current) {
			return false, i
		}

		// 3. Previous hash link.
		if current.PreviousHash != previous.Hash {
			return false, i
		}

		// 4. Proof of work: reuses the exact same rule the miner used,
		// so validation and mining can never silently disagree.
		if !block.IsValidHash(current.Hash) {
			return false, i
		}

		// 5. Timestamp ordering: chain must move forward in time.
		if current.Timestamp < previous.Timestamp {
			return false, i
		}
	}

	// 6. Balance replay across the whole chain.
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
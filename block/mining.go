package block

import "time"

const Difficulty = 4

type MiningResult struct {
	Block    Block
	Attempts int
	Duration time.Duration
}

func MineBlock(block Block) MiningResult {
	start := time.Now()
	block.Nonce = 0
	attempts := 0

	for {
		attempts++
		hash := CalculateHash(block)

		if IsValidHash(hash) {
			block.Hash = hash
			return MiningResult{
				Block:    block,
				Attempts: attempts,
				Duration: time.Since(start),
			}
		}

		block.Nonce++
	}
}

func IsValidHash(hash string) bool {
	if len(hash) < Difficulty {
		return false
	}

	prefix := ""
	for i := 0; i < Difficulty; i++ {
		prefix += "0"
	}

	return hash[:Difficulty] == prefix
}

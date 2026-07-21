package blockchain

import "toy-blockchain/block"

const (
	TargetBlockSeconds = 2
	RetargetInterval   = 5
)

func nextDifficulty(blocks []block.Block) int {
	n := len(blocks)

	if n <= 1 {
		return block.Difficulty
	}

	last := blocks[n-1]

	minedBlocks := n - 1 // exclude genesis
	if minedBlocks < RetargetInterval || minedBlocks%RetargetInterval != 0 {
		return last.Difficulty
	}

	window := blocks[n-1-RetargetInterval]
	actual := last.Timestamp - window.Timestamp
	expected := int64(RetargetInterval * TargetBlockSeconds)

	d := last.Difficulty
	switch {
	case actual < expected/2 && actual >= 0:
		d++ // blocks are coming in too fast: raise difficulty
	case actual > expected*2 && d > 1:
		d-- // blocks are coming in too slow: lower difficulty (never below 1)
	}
	return d
}

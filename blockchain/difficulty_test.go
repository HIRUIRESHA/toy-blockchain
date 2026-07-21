package blockchain

import (
	"testing"
	"toy-blockchain/block"
	"toy-blockchain/ledger"
)

func TestNextDifficultyDefaultsBeforeAnyBlocksMined(t *testing.T) {
	bc := NewBlockchain() // just genesis

	if got := nextDifficulty(bc.Blocks); got != block.Difficulty {
		t.Errorf("expected default difficulty %d before retargeting kicks in, got %d", block.Difficulty, got)
	}
}

func TestNextDifficultyHoldsBetweenRetargetIntervals(t *testing.T) {
	bc := NewBlockchain()
	bc.AddBlock([]ledger.Transaction{{Sender: "SYSTEM", Recipient: "Alice", Amount: 1}})

	firstDifficulty := bc.Blocks[len(bc.Blocks)-1].Difficulty

	bc.AddBlock([]ledger.Transaction{{Sender: "SYSTEM", Recipient: "Alice", Amount: 1}})

	if got := nextDifficulty(bc.Blocks[:2]); got != firstDifficulty {
		t.Errorf("difficulty should stay constant between retarget intervals, expected %d got %d", firstDifficulty, got)
	}
}

func TestValidChainPassesDifficultyCheck(t *testing.T) {
	bc := NewBlockchain()
	for i := 0; i < RetargetInterval+2; i++ {
		bc.AddBlock([]ledger.Transaction{{Sender: "SYSTEM", Recipient: "Alice", Amount: 1}})
	}

	if valid, idx := bc.IsValidVerbose(); !valid {
		t.Errorf("naturally mined chain should pass its own difficulty check, failed at index %d", idx)
	}
}

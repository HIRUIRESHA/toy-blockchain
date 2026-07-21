package block

import "testing"

func TestMineBlockSatisfiesDifficulty(t *testing.T) {
	b := Block{
		Index:        1,
		Timestamp:    100,
		PreviousHash: "abc",
	}

	result := MineBlock(b)

	if !IsValidHash(result.Block.Hash) {
		t.Errorf("mined hash %s does not satisfy difficulty %d", result.Block.Hash, Difficulty)
	}

	if result.Attempts < 1 {
		t.Error("expected at least one mining attempt to be reported")
	}
}

func TestIsValidHashRejectsShortHash(t *testing.T) {
	if IsValidHash("00") {
		t.Error("a hash shorter than the difficulty should never be valid")
	}
}

func TestMineBlockWithDifficultyStoresDifficultyOnBlock(t *testing.T) {
	b := Block{Index: 1, Timestamp: 100, PreviousHash: "abc"}

	result := MineBlockWithDifficulty(b, 2)

	if result.Block.Difficulty != 2 {
		t.Errorf("expected mined block to record difficulty 2, got %d", result.Block.Difficulty)
	}

	if !IsValidHashAtDifficulty(result.Block.Hash, 2) {
		t.Error("mined hash does not satisfy the requested difficulty")
	}
}

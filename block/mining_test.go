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

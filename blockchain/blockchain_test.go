package blockchain

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"toy-blockchain/ledger"
)

func TestBlockchainCreation(t *testing.T) {

	bc := NewBlockchain()

	if len(bc.Blocks) != 1 {
		t.Error("Blockchain should start with genesis block")
	}

}

func TestGenesisIsDeterministic(t *testing.T) {
	a := NewBlockchain()
	b := NewBlockchain()

	if a.Blocks[0].Hash != b.Blocks[0].Hash {
		t.Error("genesis block should be identical (and deterministic) across chains")
	}
}

func TestAddBlock(t *testing.T) {
	bc := NewBlockchain()

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	aliceAddress := ledger.AddressFromPublicKey(pub)

	bc.AddBlock([]ledger.Transaction{
		{
			Sender:    "SYSTEM",
			Recipient: aliceAddress,
			Amount:    100,
		},
	})

	tx := ledger.SignTransaction(ledger.Transaction{
		Recipient: "Bob",
		Amount:    100,
	}, priv)

	bc.AddBlock([]ledger.Transaction{tx})

	if len(bc.Blocks) != 3 {
		t.Error("Block was not added")
	}

	if !bc.IsValid() {
		t.Error("Blockchain should be valid")
	}
}

func TestMineTransactionsPaysReward(t *testing.T) {
	bc := NewBlockchain()

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	aliceAddress := ledger.AddressFromPublicKey(pub)

	bc.RequestFaucet(aliceAddress)

	tx := ledger.SignTransaction(ledger.Transaction{
		Recipient: "Bob",
		Amount:    10,
	}, priv)

	if !bc.AddTransaction(tx) {
		t.Fatal("signed transaction should be accepted")
	}

	_, mined := bc.MineTransactions("Miner1")

	if !mined {
		t.Fatal("expected pending transaction to be mined")
	}

	if bc.GetBalance("Miner1") != MiningReward {
		t.Errorf(
			"expected miner reward of %d, got %d",
			MiningReward,
			bc.GetBalance("Miner1"),
		)
	}

	if len(bc.PendingTransactions) != 0 {
		t.Error("pending pool should be cleared after mining")
	}
}

func TestMiningRewardRequiresPendingTransactions(t *testing.T) {
	bc := NewBlockchain()
	blocksBefore := len(bc.Blocks)

	_, mined1 := bc.MineTransactions("Miner1")
	_, mined2 := bc.MineTransactions("Miner1")
	_, mined3 := bc.MineTransactions("Miner1")

	if mined1 || mined2 || mined3 {
		t.Fatal("empty pending pool should not produce a block")
	}

	if len(bc.Blocks) != blocksBefore {
		t.Error("mining with an empty pending pool should not add any blocks")
	}

	if bc.GetBalance("Miner1") != 0 {
		t.Errorf("Miner1 should have no balance from empty-pool mining, got %d", bc.GetBalance("Miner1"))
	}
}

func TestFaucetGrantedOnce(t *testing.T) {
	bc := NewBlockchain()

	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	aliceAddress := ledger.AddressFromPublicKey(pub)

	first := bc.RequestFaucet(aliceAddress)
	if !first {
		t.Fatal("first faucet request for a brand-new account should succeed")
	}

	second := bc.RequestFaucet(aliceAddress)
	if second {
		t.Error("a second faucet request for the same account should be rejected")
	}

	if bc.GetBalance(aliceAddress) != FaucetAmount {
		t.Errorf(
			"expected balance %d after one faucet grant, got %d",
			FaucetAmount,
			bc.GetBalance(aliceAddress),
		)
	}
}

func TestFaucetRejectsSystemAndEmpty(t *testing.T) {
	bc := NewBlockchain()

	if bc.RequestFaucet("SYSTEM") {
		t.Error("faucet should never pay out to SYSTEM")
	}

	if bc.RequestFaucet("") {
		t.Error("faucet should reject an empty account name")
	}
}

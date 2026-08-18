package blockchain

import (
	"fmt"
	"time"
	"toy-blockchain/block"
	"toy-blockchain/ledger"
)

const MiningReward = 50

const (
	genesisTimestamp    int64  = 0
	genesisPreviousHash string = "0x0000000000000000"
)

type Blockchain struct {
	Blocks              []block.Block
	PendingTransactions []ledger.Transaction
}

func NewGenesisBlock() block.Block {
	genesis := block.Block{
		Index:        0,
		Timestamp:    genesisTimestamp,
		Transactions: []ledger.Transaction{},
		MerkleRoot:   block.CalculateMerkleRoot([]ledger.Transaction{}),
		PreviousHash: genesisPreviousHash,
		Nonce:        0,
		Difficulty:   0,
	}
	genesis.Hash = block.CalculateHash(genesis)
	return genesis
}

func NewBlockchain() *Blockchain {
	return &Blockchain{
		Blocks: []block.Block{NewGenesisBlock()},
	}
}

func (bc *Blockchain) AddBlock(transactions []ledger.Transaction) {

	lastBlock := bc.Blocks[len(bc.Blocks)-1]
	difficulty := nextDifficulty(bc.Blocks)

	newBlock := block.Block{
		Index:        lastBlock.Index + 1,
		Timestamp:    time.Now().Unix(),
		Transactions: transactions,
		MerkleRoot:   block.CalculateMerkleRoot(transactions),
		PreviousHash: lastBlock.Hash,
		Nonce:        0,
	}

	result := block.MineBlockWithDifficulty(newBlock, difficulty)
	bc.Blocks = append(bc.Blocks, result.Block)

	fmt.Printf("Block #%d mined (difficulty %d, %d attempts, %.3fs)\n",
		result.Block.Index, difficulty, result.Attempts, result.Duration.Seconds())

}

func (bc *Blockchain) AddTransaction(tx ledger.Transaction) bool {

	if tx.Sender == "SYSTEM" {
		return false
	}

	// If the transaction carries a signature, it must be valid. Unsigned
	// transactions are still allowed (see ledger.VerifySignature).
	if !ledger.VerifySignature(tx) {
		return false
	}

	balance := bc.GetAvailableBalance(tx.Sender)

	if balance < tx.Amount {
		return false
	}

	bc.PendingTransactions = append(
		bc.PendingTransactions,
		tx,
	)

	return true
}

func (bc *Blockchain) GetBalance(user string) int {

	balance := 0

	for _, block := range bc.Blocks {

		for _, tx := range block.Transactions {

			if tx.Sender == user {
				balance -= tx.Amount
			}

			if tx.Recipient == user {
				balance += tx.Amount
			}

		}

	}

	return balance
}

func (bc *Blockchain) MineTransactions(
	miner string,
) (block.Block, bool) {

	if len(bc.PendingTransactions) == 0 {
		fmt.Println("No transactions available")
		return block.Block{}, false
	}

	txs := append(
		[]ledger.Transaction{},
		bc.PendingTransactions...,
	)

	if miner != "" {
		txs = append(
			txs,
			ledger.Transaction{
				Sender:    "SYSTEM",
				Recipient: miner,
				Amount:    MiningReward,
			},
		)
	}

	bc.AddBlock(txs)

	mined :=
		bc.Blocks[len(bc.Blocks)-1]

	bc.PendingTransactions =
		[]ledger.Transaction{}

	fmt.Println(
		"Transactions mined successfully",
	)

	return mined, true
}

const FaucetAmount = 50

func (bc *Blockchain) RequestFaucet(account string) bool {

	if account == "" || account == "SYSTEM" {
		return false
	}

	if bc.hasAppearedOnChain(account) {
		return false
	}

	bc.AddBlock([]ledger.Transaction{
		{Sender: "SYSTEM", Recipient: account, Amount: FaucetAmount},
	})

	return true
}

func (bc *Blockchain) hasAppearedOnChain(account string) bool {

	for _, blk := range bc.Blocks {
		for _, tx := range blk.Transactions {
			if tx.Sender == account || tx.Recipient == account {
				return true
			}
		}
	}

	for _, tx := range bc.PendingTransactions {
		if tx.Sender == account || tx.Recipient == account {
			return true
		}
	}

	return false
}

func (bc *Blockchain) GetAvailableBalance(user string) int {

	balance := bc.GetBalance(user)

	// subtract pending transactions
	for _, tx := range bc.PendingTransactions {

		if tx.Sender == user {

			balance -= tx.Amount

		}

	}

	return balance
}

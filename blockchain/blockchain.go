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
		PreviousHash: genesisPreviousHash,
		Nonce:        0,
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

	newBlock := block.Block{
		Index:        lastBlock.Index + 1,
		Timestamp:    time.Now().Unix(),
		Transactions: transactions,
		PreviousHash: lastBlock.Hash,
		Nonce:        0,
	}

	result := block.MineBlock(newBlock)
	bc.Blocks = append(bc.Blocks, result.Block)

	fmt.Printf("Block #%d mined (%d attempts, %.3fs)\n",
		result.Block.Index, result.Attempts, result.Duration.Seconds())

}

func (bc *Blockchain) AddTransaction(tx ledger.Transaction) bool {

	// User cannot create SYSTEM transactions manually
	if tx.Sender == "SYSTEM" {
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

func (bc *Blockchain) MineTransactions(miner string) {

	if len(bc.PendingTransactions) == 0 && miner == "" {
		fmt.Println("No transactions available")
		return
	}

	txs := append([]ledger.Transaction{}, bc.PendingTransactions...)

	if miner != "" {
		txs = append(txs, ledger.Transaction{
			Sender:    "SYSTEM",
			Recipient: miner,
			Amount:    MiningReward,
		})
	}

	bc.AddBlock(txs)
	bc.PendingTransactions = []ledger.Transaction{}

	fmt.Println("Transactions mined successfully")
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

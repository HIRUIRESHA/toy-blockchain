package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"toy-blockchain/blockchain"
	"toy-blockchain/ledger"
)

type CLI struct {
	Chain *blockchain.Blockchain
}

func (cli *CLI) Run() {
	scanner := bufio.NewScanner(os.Stdin)

	for {

		fmt.Println() // creates empty line before menu

		fmt.Println("===== TOY BLOCKCHAIN MENU =====")
		fmt.Println("1. Add Transaction")
		fmt.Println("2. Mine Transactions")
		fmt.Println("3. View Blockchain")
		fmt.Println("4. View Balance")
		fmt.Println("5. Check Validity")
		fmt.Println("6. Exit")
		fmt.Print("Choose option: ")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {

		case "1":
			cli.addTransaction(scanner)

		case "2":

			cli.mineTransactions(scanner)

		case "3":
			cli.printChain()

		case "4":
			cli.viewBalances()

		case "5":
			cli.checkValidity()

		case "6":
			fmt.Println("Exiting...")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}

func (cli *CLI) addTransaction(scanner *bufio.Scanner) {

	fmt.Print("Sender: ")
	scanner.Scan()
	sender := scanner.Text()

	fmt.Print("Recipient: ")
	scanner.Scan()
	recipient := scanner.Text()

	fmt.Print("Amount: ")
	scanner.Scan()
	amountStr := scanner.Text()

	amount, err := strconv.Atoi(strings.TrimSpace(amountStr))
	if err != nil {
		fmt.Println("Invalid amount")
		return
	}

	tx := ledger.Transaction{
		Sender:    sender,
		Recipient: recipient,
		Amount:    amount,
	}

	if !ledger.ValidateTransaction(tx) {
		fmt.Println("Invalid transaction")
		return
	}

	success := cli.Chain.AddTransaction(tx)

	if !success {

		fmt.Println("Transaction rejected: insufficient balance")

		return
	}

	fmt.Println("Transaction added to pool")
}

func (cli *CLI) mineTransactions(scanner *bufio.Scanner) {

	fmt.Print("Miner name (leave blank for no reward): ")
	scanner.Scan()
	miner := strings.TrimSpace(scanner.Text())

	cli.Chain.MineTransactions(miner)
}

func (cli *CLI) printChain() {
	for _, block := range cli.Chain.Blocks {
		fmt.Println("\n--------------------")
		fmt.Println("Index:", block.Index)
		fmt.Println("Hash:", block.Hash)
		fmt.Println("PrevHash:", block.PreviousHash)
		fmt.Println("Transactions:", block.Transactions)
	}
}

func (cli *CLI) viewBalances() {

	fmt.Println("\n===== BALANCES =====")

	users := map[string]bool{}

	for _, block := range cli.Chain.Blocks {

		for _, tx := range block.Transactions {

			users[tx.Sender] = true
			users[tx.Recipient] = true

		}

	}

	for user := range users {

		if user == "SYSTEM" {
			continue
		}

		fmt.Println(
			user,
			":",
			cli.Chain.GetBalance(user),
		)

	}

}
func (cli *CLI) checkValidity() {
	valid, index := cli.Chain.IsValidVerbose()

	if valid {
		fmt.Println("Blockchain is VALID")
		return
	}

	if index >= 0 {
		fmt.Printf("Blockchain is INVALID (first failing block: index %d)\n", index)
	} else {
		fmt.Println("Blockchain is INVALID (balance replay failed: an account was overspent somewhere in the chain)")
	}
}

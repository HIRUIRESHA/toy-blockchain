package cli

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"

	"toy-blockchain/blockchain"
	"toy-blockchain/keys"
	"toy-blockchain/ledger"
	"toy-blockchain/storage"
)

type CLI struct {
	Chain     *blockchain.Blockchain
	Keys      *keys.Store
	ChainPath string
	KeysPath  string
}

func (cli *CLI) Run() {
	scanner := bufio.NewScanner(os.Stdin)

	for {

		fmt.Println() // creates empty line before menu

		fmt.Println("===== TOY BLOCKCHAIN MENU =====")
		fmt.Println("1. Add Transaction")
		fmt.Println("2. Mine Transactions")
		fmt.Println("3. Request Starter Funds")
		fmt.Println("4. View Blockchain")
		fmt.Println("5. View Balance")
		fmt.Println("6. Check Validity")
		fmt.Println("7. Generate Signing Keypair")
		fmt.Println("8. Import Competing Chain (Fork Resolution)")
		fmt.Println("9. Save & Exit")
		fmt.Print("Choose option: ")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {

		case "1":
			cli.addTransaction(scanner)
			cli.autosave()

		case "2":
			cli.mineTransactions(scanner)
			cli.autosave()

		case "3":
			cli.requestFaucet(scanner)
			cli.autosave()

		case "4":
			cli.printChain()

		case "5":
			cli.viewBalances()

		case "6":
			cli.checkValidity()

		case "7":
			cli.generateKeypair(scanner)

		case "8":
			cli.importCompetingChain(scanner)
			cli.autosave()

		case "9":
			cli.autosave()
			fmt.Println("Chain and keys saved. Exiting...")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}

func (cli *CLI) autosave() {
	if cli.ChainPath != "" {
		if err := storage.Save(cli.Chain, cli.ChainPath); err != nil {
			fmt.Println("Warning: failed to save chain:", err)
		}
	}
	if cli.KeysPath != "" && cli.Keys != nil {
		if err := cli.Keys.Save(); err != nil {
			fmt.Println("Warning: failed to save keys:", err)
		}
	}
}

func (cli *CLI) addTransaction(scanner *bufio.Scanner) {
	fmt.Print("Sender username: ")
	scanner.Scan()
	senderUser := strings.TrimSpace(scanner.Text())

	fmt.Print("Recipient address: ")
	scanner.Scan()
	recipient := strings.TrimSpace(scanner.Text())

	if !ledger.IsValidAddress(recipient) {
		fmt.Println("Invalid recipient address")
		return
	}

	fmt.Print("Amount: ")
	scanner.Scan()
	amountStr := scanner.Text()

	amount, err := strconv.Atoi(strings.TrimSpace(amountStr))
	if err != nil || amount <= 0 {
		fmt.Println("Invalid amount")
		return
	}

	// Find sender's private key using the username.
	priv, ok := cli.Keys.PrivateKey(senderUser)
	if !ok {
		fmt.Println("No keypair found for", senderUser)
		fmt.Println("Generate a keypair first using option 7")
		return
	}

	// Get the sender's public key.
	pub, ok := cli.Keys.PublicKey(senderUser)
	if !ok {
		fmt.Println("Could not retrieve public key for", senderUser)
		return
	}

	// Convert the public key into the blockchain address.
	senderAddress := ledger.AddressFromPublicKey(pub)

	tx := ledger.Transaction{
		Sender:    senderAddress,
		Recipient: recipient,
		Amount:    amount,
	}

	// Sign the complete transaction.
	tx = ledger.SignTransaction(tx, priv)

	if !ledger.ValidateTransaction(tx) {
		fmt.Println("Invalid transaction")
		return
	}

	success := cli.Chain.AddTransaction(tx)

	if !success {
		fmt.Println("Transaction rejected: insufficient balance or invalid signature")
		return
	}

	fmt.Println("Transaction added to pool")
	fmt.Println("Sender address:", tx.Sender)
}

func (cli *CLI) mineTransactions(scanner *bufio.Scanner) {
	fmt.Print("Miner name (leave blank for no reward): ")

	scanner.Scan()
	miner := strings.TrimSpace(scanner.Text())

	_, mined := cli.Chain.MineTransactions(miner)

	if !mined {
		fmt.Println("No block was mined")
	}
}

func (cli *CLI) requestFaucet(scanner *bufio.Scanner) {
	fmt.Print("Account address: ")
	scanner.Scan()
	account := strings.TrimSpace(scanner.Text())

	if account == "" {
		fmt.Println("Account address cannot be empty")
		return
	}

	// Blockchain addresses must be exactly 32 bytes = 64 hex characters.
	if len(account) != 64 {
		fmt.Println("Invalid address: address must be exactly 64 hexadecimal characters")
		return
	}

	if _, err := hex.DecodeString(account); err != nil {
		fmt.Println("Invalid address: address must contain only hexadecimal characters")
		return
	}

	if account == "SYSTEM" {
		fmt.Println("Invalid address: SYSTEM cannot receive starter funds")
		return
	}

	if cli.Chain.RequestFaucet(account) {
		fmt.Println("Starter funds granted to", account)
	} else {
		fmt.Println("Faucet request rejected (already funded, empty, or SYSTEM)")
	}
}

func (cli *CLI) printChain() {
	for _, blk := range cli.Chain.Blocks {
		fmt.Println("\n--------------------")
		fmt.Println("Index:", blk.Index)
		fmt.Println("Difficulty:", blk.Difficulty)
		fmt.Println("Hash:", blk.Hash)
		fmt.Println("PrevHash:", blk.PreviousHash)
		fmt.Println("MerkleRoot:", blk.MerkleRoot)
		fmt.Println("Transactions:", blk.Transactions)
	}
}

func (cli *CLI) viewBalances() {

	fmt.Println("\n===== BALANCES =====")

	users := map[string]bool{}

	for _, blk := range cli.Chain.Blocks {
		for _, tx := range blk.Transactions {
			users[tx.Sender] = true
			users[tx.Recipient] = true
		}
	}

	for user := range users {
		if user == "SYSTEM" {
			continue
		}
		fmt.Println(user, ":", cli.Chain.GetBalance(user))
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

func (cli *CLI) generateKeypair(scanner *bufio.Scanner) {
	fmt.Print("Username: ")
	scanner.Scan()
	user := strings.TrimSpace(scanner.Text())

	if user == "" {
		fmt.Println("Username cannot be empty")
		return
	}

	if err := cli.Keys.Generate(user); err != nil {
		fmt.Println("Could not generate keypair:", err)
		return
	}

	if err := cli.Keys.Save(); err != nil {
		fmt.Println("Warning: failed to save keys:", err)
		return
	}

	pub, ok := cli.Keys.PublicKey(user)
	if !ok {
		fmt.Println("Keypair generated, but could not retrieve public key")
		return
	}

	address := ledger.AddressFromPublicKey(pub)

	fmt.Println("Keypair generated and saved for", user)
	fmt.Println("Address:", address)
	fmt.Println("Use this address when specifying the recipient.")
}

func (cli *CLI) importCompetingChain(scanner *bufio.Scanner) {
	fmt.Print("Path to competing chain JSON file: ")
	scanner.Scan()
	path := strings.TrimSpace(scanner.Text())

	candidate, err := storage.Load(path)
	if err != nil {
		fmt.Println("Could not load candidate chain:", err)
		return
	}

	ok, msg := cli.Chain.ResolveFork(candidate)
	if ok {
		fmt.Println("Fork resolved:", msg)
	} else {
		fmt.Println("Fork rejected:", msg)
	}
}

package main

import (
	"flag"
	"fmt"
	"strings"

	"toy-blockchain/block"
	"toy-blockchain/blockchain"
	"toy-blockchain/cli"
	"toy-blockchain/keys"
	"toy-blockchain/node"
	"toy-blockchain/storage"
)

func main() {
	difficulty := flag.Int("difficulty", block.Difficulty, "starting number of leading zero hex digits required in a block hash")
	chainFile := flag.String("chain", "blockchain.json", "path to the JSON file used to persist the blockchain between runs")
	keysFile := flag.String("keys", "keys.json", "path to the JSON file used to persist signing keypairs between runs")
	addr := flag.String("addr", "127.0.0.1:9000", "address for the blockchain node HTTP server")
	peers := flag.String("peers", "", "comma-separated list of peer node URLs")
	flag.Parse()

	if *difficulty < 1 {
		fmt.Println("difficulty must be at least 1; using default of", block.Difficulty)
	} else {
		block.Difficulty = *difficulty
	}

	var chain *blockchain.Blockchain

	if storage.Exists(*chainFile) {
		loaded, err := storage.Load(*chainFile)
		if err != nil {
			fmt.Println("Could not load existing chain from", *chainFile+":", err)
			fmt.Println("Starting a fresh blockchain instead.")
			chain = blockchain.NewBlockchain()
		} else if valid, idx := loaded.IsValidVerbose(); !valid {
			fmt.Printf("Existing chain at %s failed validation (block %d) - starting a fresh blockchain instead.\n", *chainFile, idx)
			chain = blockchain.NewBlockchain()
		} else {
			chain = loaded
			fmt.Printf("Loaded existing blockchain from %s (%d blocks)\n", *chainFile, len(chain.Blocks))
		}
	} else {
		chain = blockchain.NewBlockchain()
		fmt.Println("No existing chain found - starting a fresh blockchain.")
	}

	keyStore, err := keys.Load(*keysFile)
	if err != nil {
		fmt.Println("Could not load keystore from", *keysFile+":", err)
		fmt.Println("Starting with an empty keystore instead.")
		keyStore = keys.NewEmpty(*keysFile)
	}

	var peerList []string

	if strings.TrimSpace(*peers) != "" {
		peerList = strings.Split(*peers, ",")
	}

	n := node.New(
		*addr,
		peerList,
		chain,
		keyStore,
	)

	go func() {
		fmt.Println("Node listening on", n.Addr)

		if err := n.Start(); err != nil {
			fmt.Println("Node server error:", err)
		}
	}()

	c := cli.CLI{
		Chain:     chain,
		Keys:      keyStore,
		ChainPath: *chainFile,
		KeysPath:  *keysFile,
	}

	c.Run()
}

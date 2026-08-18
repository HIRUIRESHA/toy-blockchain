package node

import (
	"sync"

	"toy-blockchain/blockchain"
	"toy-blockchain/keys"
)

type Node struct {
	Addr string

	mu sync.RWMutex

	Peers []string
	Chain *blockchain.Blockchain
	Keys  *keys.Store

	seenTransactions map[string]struct{}
	seenBlocks       map[string]struct{}
}

func New(
	addr string,
	peers []string,
	chain *blockchain.Blockchain,
	keyStore *keys.Store,
) *Node {

	if chain == nil {
		chain = blockchain.NewBlockchain()
	}

	return &Node{
		Addr:             addr,
		Peers:            peers,
		Chain:            chain,
		Keys:             keyStore,
		seenTransactions: make(map[string]struct{}),
		seenBlocks:       make(map[string]struct{}),
	}
}

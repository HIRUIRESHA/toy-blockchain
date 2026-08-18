package node

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"toy-blockchain/block"
	"toy-blockchain/ledger"
)

func (n *Node) hasSeenTransaction(id string) bool {
	n.mu.RLock()
	defer n.mu.RUnlock()

	_, exists := n.seenTransactions[id]

	return exists
}

func (n *Node) markTransactionSeen(id string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.seenTransactions[id] = struct{}{}
}

func (n *Node) hasSeenBlock(hash string) bool {
	n.mu.RLock()
	defer n.mu.RUnlock()

	_, exists := n.seenBlocks[hash]

	return exists
}

func (n *Node) markBlockSeen(hash string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.seenBlocks[hash] = struct{}{}
}

func (n *Node) getPeers() []string {
	n.mu.RLock()
	defer n.mu.RUnlock()

	peers := make([]string, len(n.Peers))
	copy(peers, n.Peers)

	return peers
}

func (n *Node) rememberTransaction(id string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()

	if _, exists := n.seenTransactions[id]; exists {
		return false
	}

	n.seenTransactions[id] = struct{}{}

	return true
}

func (n *Node) rememberBlock(hash string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()

	if _, exists := n.seenBlocks[hash]; exists {
		return false
	}

	n.seenBlocks[hash] = struct{}{}

	return true
}

func (n *Node) broadcastTransaction(tx ledger.Transaction) {
	peers := n.getPeers()

	body, err := json.Marshal(tx)
	if err != nil {
		log.Printf("[%s] could not encode transaction for gossip: %v", n.Addr, err)
		return
	}

	client := &http.Client{
		Timeout: 3 * time.Second,
	}

	txID := ledger.TransactionID(tx)

	for _, peer := range peers {
		url := peer + "/transactions"

		req, err := http.NewRequest(
			http.MethodPost,
			url,
			bytes.NewReader(body),
		)
		if err != nil {
			log.Printf(
				"[%s] could not create gossip request for %s: %v",
				n.Addr,
				peer,
				err,
			)
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Blockchain-Gossip", "true")

		resp, err := client.Do(req)
		if err != nil {
			log.Printf(
				"[%s] transaction %s gossip to %s failed: %v",
				n.Addr,
				txID,
				peer,
				err,
			)
			continue
		}

		resp.Body.Close()

		log.Printf(
			"[%s] gossiped transaction %s to %s (status %d)",
			n.Addr,
			txID,
			peer,
			resp.StatusCode,
		)
	}
}

func (n *Node) acceptTransaction(tx ledger.Transaction) (bool, bool) {
	txID := ledger.TransactionID(tx)

	n.mu.Lock()
	defer n.mu.Unlock()

	if _, exists := n.seenTransactions[txID]; exists {
		return false, true
	}

	if !n.Chain.AddTransaction(tx) {
		return false, false
	}

	n.seenTransactions[txID] = struct{}{}

	return true, false
}

func (n *Node) acceptBlock(
	incoming block.Block,
) (bool, bool, string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if _, exists := n.seenBlocks[incoming.Hash]; exists {
		return false, true, "duplicate block"
	}

	accepted, msg :=
		n.Chain.AppendValidatedBlock(incoming)

	if !accepted {
		return false, false, msg
	}

	n.seenBlocks[incoming.Hash] = struct{}{}

	return true, false, msg
}

func (n *Node) broadcastBlock(blk block.Block) {
	peers := n.getPeers()

	body, err := json.Marshal(blk)
	if err != nil {
		log.Printf(
			"[%s] could not encode block for gossip: %v",
			n.Addr,
			err,
		)
		return
	}

	client := &http.Client{
		Timeout: 3 * time.Second,
	}

	for _, peer := range peers {
		url := peer + "/blocks"

		req, err := http.NewRequest(
			http.MethodPost,
			url,
			bytes.NewReader(body),
		)
		if err != nil {
			log.Printf(
				"[%s] could not create block gossip request for %s: %v",
				n.Addr,
				peer,
				err,
			)
			continue
		}

		req.Header.Set(
			"Content-Type",
			"application/json",
		)

		resp, err := client.Do(req)
		if err != nil {
			log.Printf(
				"[%s] block #%d gossip to %s failed: %v",
				n.Addr,
				blk.Index,
				peer,
				err,
			)
			continue
		}

		resp.Body.Close()

		log.Printf(
			"[%s] gossiped block #%d %s to %s (status %d)",
			n.Addr,
			blk.Index,
			blk.Hash,
			peer,
			resp.StatusCode,
		)
	}
}

func (n *Node) minePending(
	miner string,
) (block.Block, bool) {
	n.mu.Lock()

	minedBlock, mined :=
		n.Chain.MineTransactions(miner)

	if mined {
		n.seenBlocks[minedBlock.Hash] =
			struct{}{}
	}

	n.mu.Unlock()

	if !mined {
		return block.Block{}, false
	}

	go n.broadcastBlock(minedBlock)

	return minedBlock, true
}

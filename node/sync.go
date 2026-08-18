package node

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"toy-blockchain/blockchain"
)

func (n *Node) syncFromPeers() (bool, string) {
	peers := n.getPeers()

	if len(peers) == 0 {
		return false, "no peers configured"
	}

	client := &http.Client{
		Timeout: 3 * time.Second,
	}

	var bestCandidate *blockchain.Blockchain
	bestPeer := ""

	n.mu.RLock()
	currentLength := len(n.Chain.Blocks)
	n.mu.RUnlock()

	for _, peer := range peers {
		resp, err := client.Get(peer + "/chain")
		if err != nil {
			log.Printf(
				"[%s] sync request to %s failed: %v",
				n.Addr,
				peer,
				err,
			)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()

			log.Printf(
				"[%s] peer %s returned HTTP %d during sync",
				n.Addr,
				peer,
				resp.StatusCode,
			)

			continue
		}

		var candidate blockchain.Blockchain

		err = json.NewDecoder(resp.Body).Decode(&candidate)
		resp.Body.Close()

		if err != nil {
			log.Printf(
				"[%s] could not decode chain from %s: %v",
				n.Addr,
				peer,
				err,
			)

			continue
		}

		// Chain synchronization is about confirmed history.
		// Do not copy another node's mempool directly.
		candidate.PendingTransactions = nil

		if len(candidate.Blocks) <= currentLength {
			continue
		}

		valid, _ := candidate.IsValidVerbose()
		if !valid {
			log.Printf(
				"[%s] rejected invalid chain from %s",
				n.Addr,
				peer,
			)

			continue
		}

		if bestCandidate == nil ||
			len(candidate.Blocks) > len(bestCandidate.Blocks) {

			candidateCopy := candidate
			bestCandidate = &candidateCopy
			bestPeer = peer
		}
	}

	if bestCandidate == nil {
		return false, "no longer valid peer chain found"
	}

	n.mu.Lock()
	ok, msg := n.Chain.ResolveFork(bestCandidate)
	n.mu.Unlock()

	if !ok {
		return false, msg
	}

	log.Printf(
		"[%s] synchronized from %s: %s",
		n.Addr,
		bestPeer,
		msg,
	)

	return true, fmt.Sprintf(
		"synchronized from %s: %s",
		bestPeer,
		msg,
	)
}

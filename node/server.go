package node

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"toy-blockchain/block"

	"toy-blockchain/blockchain"
	"toy-blockchain/ledger"
)

func (n *Node) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/chain", n.handleChain)
	mux.HandleFunc("/height", n.handleHeight)
	mux.HandleFunc("/balance", n.handleBalance)
	mux.HandleFunc("/pending", n.handlePending)
	mux.HandleFunc("/peers", n.handlePeers)
	mux.HandleFunc("/transactions", n.handleTransaction)
	mux.HandleFunc("/blocks", n.handleBlock)
	mux.HandleFunc("/mine", n.handleMine)
	mux.HandleFunc("/sync", n.handleSync)

	return mux
}

func (n *Node) Start() error {
	return http.ListenAndServe(n.Addr, n.Handler())
}

func (n *Node) handleChain(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	n.mu.RLock()

	snapshot := blockchain.Blockchain{
		Blocks: append(
			[]block.Block(nil),
			n.Chain.Blocks...,
		),
		PendingTransactions: append(
			[]ledger.Transaction(nil),
			n.Chain.PendingTransactions...,
		),
	}

	n.mu.RUnlock()

	json.NewEncoder(w).Encode(snapshot)
}

func (n *Node) handleHeight(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	n.mu.RLock()

	height := len(n.Chain.Blocks) - 1
	head := ""

	if len(n.Chain.Blocks) > 0 {
		head = n.Chain.Blocks[len(n.Chain.Blocks)-1].Hash
	}

	n.mu.RUnlock()

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(
		map[string]interface{}{
			"height": height,
			"head":   head,
		},
	)
}

func (n *Node) handleBalance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	account := r.URL.Query().Get("account")

	if account == "" {
		http.Error(w, "account is required", http.StatusBadRequest)
		return
	}

	n.mu.RLock()
	balance := n.Chain.GetBalance(account)
	n.mu.RUnlock()

	json.NewEncoder(w).Encode(map[string]interface{}{
		"account": account,
		"balance": balance,
	})
}

func (n *Node) handlePending(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	n.mu.RLock()

	pending := append(
		[]ledger.Transaction{},
		n.Chain.PendingTransactions...,
	)

	n.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"count":        len(pending),
		"transactions": pending,
	})
}

func (n *Node) handleTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	isGossip := r.Header.Get("X-Blockchain-Gossip") == "true"

	var tx ledger.Transaction

	if isGossip {
		if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
			http.Error(w, "invalid transaction JSON", http.StatusBadRequest)
			return
		}

		if !ledger.ValidateTransaction(tx) {
			http.Error(w, "invalid transaction", http.StatusBadRequest)
			return
		}

		if !ledger.VerifySignature(tx) {
			http.Error(w, "invalid transaction signature", http.StatusBadRequest)
			return
		}
	} else {
		var request struct {
			Sender    string `json:"sender"`
			Recipient string `json:"recipient"`
			Amount    int    `json:"amount"`
		}

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		if request.Sender == "" ||
			request.Recipient == "" ||
			request.Amount <= 0 {
			http.Error(w, "invalid transaction data", http.StatusBadRequest)
			return
		}

		priv, ok := n.Keys.PrivateKey(request.Sender)
		if !ok {
			http.Error(
				w,
				"sender keypair not found",
				http.StatusBadRequest,
			)
			return
		}

		tx = ledger.Transaction{
			Recipient: request.Recipient,
			Amount:    request.Amount,
		}

		tx = ledger.SignTransaction(tx, priv)

		if !ledger.ValidateTransaction(tx) {
			http.Error(w, "invalid transaction", http.StatusBadRequest)
			return
		}
	}

	txID := ledger.TransactionID(tx)

	if n.hasSeenTransaction(txID) {
		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":        "duplicate transaction ignored",
			"transaction_id": txID,
		})

		return
	}

	n.mu.Lock()

	if _, exists := n.seenTransactions[txID]; exists {
		n.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":        "duplicate transaction ignored",
			"transaction_id": txID,
		})

		return
	}

	accepted := n.Chain.AddTransaction(tx)

	if accepted {
		n.seenTransactions[txID] = struct{}{}
	}

	n.mu.Unlock()

	if !accepted {
		http.Error(w, "transaction rejected", http.StatusBadRequest)
		return
	}

	log.Printf(
		"[%s] accepted transaction %s: %s -> %s amount=%d",
		n.Addr,
		txID,
		tx.Sender,
		tx.Recipient,
		tx.Amount,
	)
	go n.broadcastTransaction(tx)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":        "transaction accepted",
		"transaction_id": txID,
		"transaction":    tx,
	})
}

func (n *Node) handleSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	ok, msg := n.syncFromPeers()

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	if !ok {
		json.NewEncoder(w).Encode(
			map[string]interface{}{
				"changed": false,
				"message": msg,
			},
		)

		return
	}

	json.NewEncoder(w).Encode(
		map[string]interface{}{
			"changed": true,
			"message": msg,
		},
	)
}

func (n *Node) handlePeers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	peers := n.getPeers()

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"count": len(peers),
		"peers": peers,
	})
}

func (n *Node) handleBlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	var incoming block.Block

	if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
		http.Error(
			w,
			"invalid block JSON",
			http.StatusBadRequest,
		)
		return
	}

	if incoming.Hash == "" {
		http.Error(
			w,
			"block hash is required",
			http.StatusBadRequest,
		)
		return
	}

	accepted, duplicate, msg := n.acceptBlock(incoming)

	if duplicate {
		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "duplicate block ignored",
			"hash":    incoming.Hash,
		})

		return
	}

	if !accepted {
		log.Printf(
			"[%s] could not append block #%d %s: %s",
			n.Addr,
			incoming.Index,
			incoming.Hash,
			msg,
		)

		// A block that does not extend our current head may indicate
		// that we are behind or on a competing fork.
		if msg == "incoming block does not extend current head" ||
			strings.HasPrefix(msg, "unexpected block index") {

			go n.syncFromPeers()

			http.Error(
				w,
				msg,
				http.StatusConflict,
			)

			return
		}

		// Other failures mean the block itself is invalid.
		http.Error(
			w,
			msg,
			http.StatusBadRequest,
		)

		return
	}

	log.Printf(
		"[%s] accepted block #%d %s",
		n.Addr,
		incoming.Index,
		incoming.Hash,
	)

	go n.broadcastBlock(incoming)

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(http.StatusAccepted)

	json.NewEncoder(w).Encode(
		map[string]interface{}{
			"message": "block accepted",
			"index":   incoming.Index,
			"hash":    incoming.Hash,
		},
	)
}

func (n *Node) handleMine(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	var request struct {
		Miner string `json:"miner"`
	}

	if r.Body != nil {
		_ = json.NewDecoder(
			r.Body,
		).Decode(&request)
	}

	blk, mined := n.minePending(
		request.Miner,
	)

	if !mined {
		http.Error(
			w,
			"no pending transactions to mine",
			http.StatusBadRequest,
		)
		return
	}

	log.Printf(
		"[%s] mined block #%d %s",
		n.Addr,
		blk.Index,
		blk.Hash,
	)

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(
		map[string]interface{}{
			"message": "block mined",
			"block":   blk,
		},
	)
}

````markdown
# Toy Blockchain — Networked Multi-Node Blockchain

A networked blockchain and ledger simulator implemented from scratch using **Go (Golang)**.

This project extends a single-node toy blockchain into a **multi-node blockchain network** where independent nodes communicate over HTTP, propagate signed transactions and mined blocks, synchronize their chains, and resolve blockchain forks.

The project demonstrates blockchain fundamentals together with networking concepts such as peer communication, transaction gossip, block gossip, de-duplication, chain synchronization, fork resolution, blockchain reorganization, persistent storage, and concurrency safety.

---

# Project Overview

A blockchain is a distributed ledger where transactions are grouped into blocks.

Each block contains transaction data, a hash of its own contents, and the hash of the previous block.

This creates a linked structure:

```text
Genesis Block
      |
      v
   Block 1
      |
      v
   Block 2
      |
      v
   Block 3
````

If a previous block is modified, its hash changes and the blockchain validation process detects the modification.

This project started as a single-node blockchain and was extended into a networked blockchain containing multiple independent nodes.

Each node maintains its own:

* blockchain
* pending transaction pool
* peer list
* seen transaction set
* seen block set
* Ed25519 key store
* persistent chain file

Nodes communicate with each other using HTTP.

---

# Technologies Used

* **Programming Language:** Go 1.22+
* **Hashing Algorithm:** SHA-256
* **Digital Signatures:** Ed25519
* **Consensus / Mining:** Proof of Work
* **Networking:** HTTP
* **Persistence:** JSON
* **Concurrency:** Goroutines and `sync.RWMutex`
* **Testing:** Go testing package
* **Concurrency Testing:** Go Race Detector

---

# Main Features

## Multi-Node Blockchain Network

The application supports multiple independent blockchain nodes running on localhost.

Example topology:

```text
Node 9000 <----> Node 9001 <----> Node 9002
```

Each node runs as an independent HTTP server.

Nodes can communicate with their configured peers to exchange:

* signed transactions
* mined blocks
* blockchain state

---

# Ed25519 Signed Transactions

Transactions are signed using Ed25519 public/private key cryptography.

Each normal transaction contains:

```text
Sender
Recipient
Amount
PublicKey
Signature
```

A user owns a private key and a public key.

The private key is used to sign a transaction.

The public key is included with the transaction so other nodes can verify the signature.

```text
Private Key
     |
     v
Sign Transaction
     |
     v
Signed Transaction
     |
     v
Other Node
     |
     v
Verify Using Public Key
```

---

# Blockchain Address Generation

Blockchain addresses are derived from Ed25519 public keys.

```text
Public Key
    |
    v
 SHA-256
    |
    v
Blockchain Address
```

This means the sender address is cryptographically connected to the user's public key.

---

# Transaction Validation

Before a normal transaction is accepted, the blockchain checks:

* sender is not `SYSTEM`
* amount is valid
* signature is valid
* public key matches the sender address
* sender has enough available balance
* pending transactions do not cause overspending

Transactions with invalid signatures are rejected.

Transactions modified after signing are also rejected.

---

# Transaction ID

Each transaction has a deterministic transaction ID.

The ID is generated from transaction data using SHA-256.

The same transaction always produces the same transaction ID.

Transaction IDs are used for:

* identifying transactions
* detecting duplicates
* preventing repeated transaction gossip

---

# Pending Transaction Pool

Valid transactions are first stored in a pending transaction pool, also called a mempool.

Example:

```text
Pending Transactions

Alice -> Bob   : 10
Alice -> Carol : 5
```

Pending transactions are not yet confirmed.

They become confirmed only after they are included in a mined block.

---

# Double-Spend Protection

The blockchain calculates both confirmed balance and available balance.

Confirmed balance is calculated from transactions already included in blocks.

Available balance also subtracts pending outgoing transactions.

Example:

```text
Alice confirmed balance = 50

Pending:
Alice -> Bob = 40
```

Alice's available balance becomes:

```text
50 - 40 = 10
```

A second transaction trying to spend another 40 is rejected.

---

# Faucet / Starter Funds

The project includes a simple faucet mechanism for testing.

A new blockchain address can request starter funds.

Example:

```text
SYSTEM -> Alice : 50
```

The faucet prevents repeated funding of the same account.

The `SYSTEM` account is reserved for special blockchain-generated transactions.

Normal users cannot manually create `SYSTEM` transactions.

---

# Mining Reward

The blockchain supports mining rewards.

When pending transactions are mined, a reward transaction can be added for the miner.

Example:

```text
SYSTEM -> Miner : 50
```

The mining reward is defined in the blockchain package.

---

# Block Structure

Each block stores information such as:

```text
Index
Timestamp
Transactions
MerkleRoot
PreviousHash
Hash
Nonce
Difficulty
```

Example:

```text
Block
|
|-- Index
|-- Timestamp
|-- Transactions
|-- MerkleRoot
|-- PreviousHash
|-- Hash
|-- Nonce
|-- Difficulty
```

---

# SHA-256 Hashing

Each block has a SHA-256 hash calculated from the block contents.

The hash works as a digital fingerprint.

Example:

```text
Original Block
      |
      v
Hash = abc123
```

If the transaction data is modified:

```text
Modified Block
      |
      v
Hash = xyz789
```

The changed hash allows tampering to be detected.

---

# Merkle Root

Each block includes a Merkle root calculated from its transactions.

The Merkle root provides a compact cryptographic summary of all transactions inside the block.

If a transaction is modified, the Merkle root changes.

This provides another integrity check during blockchain validation.

---

# Previous Hash Linking

Each block stores the hash of the previous block.

Example:

```text
Block 1

Hash:
ABC123
```

The next block stores:

```text
Block 2

PreviousHash:
ABC123
```

This creates the blockchain connection.

---

# Deterministic Genesis Block

Every blockchain starts with the same deterministic genesis block.

The genesis block uses fixed values so all independent nodes begin with the same blockchain root.

Example:

```text
Index        = 0
Timestamp    = 0
PreviousHash = 0x0000000000000000
Difficulty   = 0
```

Because the genesis block is deterministic, independently started nodes can synchronize with each other.

---

# Proof-of-Work Mining

Mining searches for a valid block hash by repeatedly changing the nonce.

Example:

```text
Nonce 1
Hash = 83ac123...
Invalid

Nonce 2
Hash = 67bd892...
Invalid

Nonce 8521
Hash = 0000ab45...
Valid
```

The number of required leading zeros depends on the difficulty.

---

# Mining Pending Transactions

Pending transactions can be mined into a block.

Example:

```text
Before Mining

Pending:
Alice -> Bob : 10
```

After mining:

```text
Blockchain

Block #5
|
|-- Alice -> Bob : 10
```

The transaction is then removed from the pending pool.

---

# Difficulty Handling

The project supports block difficulty and difficulty validation.

The blockchain checks that mined blocks satisfy the required Proof-of-Work difficulty.

Difficulty can also be adjusted according to the project's difficulty-retargeting logic.

---

# Blockchain Validation

The blockchain validation logic checks:

* deterministic genesis block
* block indexes
* block hashes
* previous-hash connections
* Merkle roots
* proof-of-work
* block difficulty
* transaction signatures
* transaction validity
* account balances
* overspending
* blockchain integrity

If any block is modified incorrectly, blockchain validation fails.

---

# Tamper Detection

The project includes tests for tampering.

Examples of detected tampering include:

* changing a transaction amount after signing
* changing a transaction inside a mined block
* modifying the genesis block
* modifying block data without re-mining

Example:

```text
Original Signed Transaction

Alice -> Bob : 20
```

Modified:

```text
Alice -> Bob : 999999
```

The original signature no longer matches the modified transaction.

The chain is therefore rejected as invalid.

---

# Transaction Gossip

When a node receives a valid new transaction, it broadcasts that transaction to its configured peers.

Example:

```text
Client
   |
   v
Node 9000
   |
   v
Node 9001
   |
   v
Node 9002
```

This allows pending transactions to propagate throughout the network.

A receiving peer does not sign the transaction again.

Instead, it independently verifies:

* transaction structure
* digital signature
* sender address
* available balance

before accepting it.

---

# Transaction De-Duplication

Blockchain networks can contain loops.

Example:

```text
Node A <----> Node B <----> Node C
```

Without duplicate protection, the same transaction could travel forever:

```text
A -> B -> C -> B -> A -> ...
```

Each node therefore maintains a set of seen transaction IDs.

If the transaction ID has already been processed, the node ignores the duplicate.

---

# Block Gossip

When a node mines a new block, it broadcasts the block to its peers.

Example:

```text
Node 9000 mines Block #5
          |
          v
       Node 9001
          |
          v
       Node 9002
```

Receiving peers independently validate the block before adding it to their blockchain.

The node verifies that the block:

* has a valid hash
* satisfies Proof-of-Work
* has the correct previous hash
* contains valid transactions
* contains valid signatures
* produces a valid resulting blockchain state

---

# Block De-Duplication

Each node stores hashes of blocks it has already processed.

If the same block is received again, it is ignored.

This prevents block gossip loops.

Example:

```text
A sends Block X to B
B sends Block X back to A
A already knows Block X
A ignores duplicate
```

---

# Mempool Cleanup After Block Confirmation

Suppose all nodes know this pending transaction:

```text
Alice -> Bob : 10
```

Node 9000 mines a block containing the transaction.

When Nodes 9001 and 9002 receive that block, they remove the confirmed transaction from their own pending transaction pools.

Example:

```text
Before:

Node 9001 Pending:
TX1
TX2
```

Incoming block contains:

```text
TX1
```

After:

```text
Node 9001 Pending:
TX2
```

---

# Chain Synchronization

A lagging node can synchronize its blockchain from its configured peers.

Example:

```text
Node 9000
Height = 4

Node 9001
Height = 0
```

Node 9001 calls:

```text
POST /sync
```

It retrieves peer chains, validates them, and selects the best valid candidate.

After synchronization:

```text
Node 9000
Height = 4

Node 9001
Height = 4
```

The synchronization process does not blindly copy another node's mempool.

It synchronizes confirmed blockchain history.

---

# Best Peer Chain Selection

When synchronizing, a node checks multiple configured peers.

It does not immediately stop after checking the first peer.

Example:

```text
Current Node
Height = 5

Peer A
Height = 4

Peer B
Height = 8

Peer C
Height = 6
```

The node validates the available peer chains and selects the preferred valid candidate according to the project's chain-selection rule.

---

# Fork Resolution

A blockchain fork happens when nodes temporarily have different valid blockchain histories.

Example:

```text
                 Block 2A
               /
Genesis -> Block 1
               \
                 Block 2B
```

If one branch later becomes preferred according to the chain-selection rule, the losing node reorganizes to the winning branch.

Example:

```text
Node A:

Genesis -> Block 1 -> Block 2A
```

Node B:

```text
Genesis -> Block 1 -> Block 2B -> Block 3B
```

After synchronization, Node A adopts Node B's preferred valid chain.

---

# Blockchain Reorganization

A chain reorganization occurs when a node replaces its current branch with a better valid branch.

Example:

```text
Before:

Genesis -> Block 1 -> Block 2A
```

Candidate:

```text
Genesis -> Block 1 -> Block 2B -> Block 3B
```

After reorganization:

```text
Genesis -> Block 1 -> Block 2B -> Block 3B
```

The node finds the common ancestor and replaces the losing branch.

---

# Orphaned Transaction Recovery

Transactions inside abandoned blocks should not automatically disappear.

If a transaction existed only in the losing branch and is still valid under the new winning chain, it is returned to the pending pool.

Example:

```text
Losing Block:

Block 2A
|
|-- Alice -> Bob : 10
```

Winning chain:

```text
Genesis -> Block 1 -> Block 2B -> Block 3B
```

After the reorganization:

```text
Pending Transactions:

Alice -> Bob : 10
```

The project also prevents transactions already confirmed in the new winning chain from being re-added to the mempool.

---

# Automatic Fork / Out-of-Sync Recovery

When an incoming block cannot extend the node's current head, this may indicate:

* the node is behind
* the sender is on another valid fork

Instead of automatically assuming the block is malicious, the node can trigger peer synchronization.

A genuinely invalid block is still rejected.

Example:

```text
Incoming block does not extend current head
          |
          v
Possible fork / lag
          |
          v
Synchronize from peers
          |
          v
Validate candidate chains
          |
          v
Resolve fork
```

---

# Persistent Storage

Blockchain state can be saved to JSON files.

Example:

```text
chain9000.json
chain9001.json
chain9002.json
```

Key stores can also be stored separately:

```text
keys9000.json
keys9001.json
keys9002.json
```

This allows each node to keep independent state between runs.

---

# Restart Persistence

A node can be stopped and restarted using the same chain file.

Example:

```text
Before Restart:

Height = 4
Head   = 000035...
```

The node saves its chain and exits.

After restarting with the same chain file:

```text
Height = 4
Head   = 000035...
```

This confirms that blockchain history persists across node restarts.

---

# Concurrency Safety

The node uses Go synchronization primitives such as:

```go
sync.RWMutex
```

to protect shared state including:

* blockchain
* pending transactions
* peer lists
* seen transaction IDs
* seen block hashes

The project also uses goroutines for asynchronous gossip.

Example:

```go
go n.broadcastTransaction(tx)
```

and:

```go
go n.broadcastBlock(block)
```

---

# Race Detector

The project is tested using Go's race detector.

Run:

```powershell
go test -race ./...
```

The race detector checks for unsafe concurrent access to shared memory.

The current implementation passes the race detector tests.

---

# HTTP API

Each node exposes an HTTP API.

Main endpoints:

```text
GET  /chain
GET  /height
GET  /balance?account=<address>
GET  /pending
GET  /peers

POST /transactions
POST /blocks
POST /mine
POST /sync
```

---

# GET /chain

Returns the node's current blockchain state.

Example:

```powershell
Invoke-WebRequest "http://127.0.0.1:9000/chain"
```

---

# GET /height

Returns the current blockchain height and head hash.

Example:

```powershell
(Invoke-WebRequest "http://127.0.0.1:9000/height").Content
```

Example response:

```json
{
  "height": 5,
  "head": "0000203d6240cde8..."
}
```

---

# GET /balance

Returns the confirmed balance of an account.

Example:

```powershell
Invoke-WebRequest "http://127.0.0.1:9000/balance?account=<address>"
```

---

# GET /pending

Returns the node's current pending transaction pool.

Example:

```powershell
(Invoke-WebRequest "http://127.0.0.1:9000/pending").Content
```

Example:

```json
{
  "count": 0,
  "transactions": []
}
```

---

# GET /peers

Returns the node's configured peers.

Example:

```powershell
(Invoke-WebRequest "http://127.0.0.1:9000/peers").Content
```

---

# POST /transactions

Creates or receives a transaction.

Example local transaction request:

```powershell
$body = @{
    sender = "alice"
    recipient = "<recipient-address>"
    amount = 4
} | ConvertTo-Json

Invoke-WebRequest `
    -Uri "http://127.0.0.1:9000/transactions" `
    -Method POST `
    -ContentType "application/json" `
    -Body $body
```

The node signs the transaction using the sender's locally stored private key.

Peer-gossiped transactions are already signed and are verified rather than signed again.

---

# POST /blocks

Receives a mined block from another node.

The node validates the block before accepting it.

Duplicate blocks are ignored.

Invalid blocks are rejected.

---

# POST /mine

Mines pending transactions into a new block.

Example:

```powershell
$mineBody = @{
    miner = ""
} | ConvertTo-Json

Invoke-WebRequest `
    -Uri "http://127.0.0.1:9000/mine" `
    -Method POST `
    -ContentType "application/json" `
    -Body $mineBody
```

After mining, the node broadcasts the new block to peers.

---

# POST /sync

Synchronizes the node from its configured peers.

Example:

```powershell
Invoke-WebRequest `
    -Uri "http://127.0.0.1:9001/sync" `
    -Method POST
```

The node checks available peer chains and adopts a preferred valid chain when appropriate.

---

# Command Line Interface

The project also includes a CLI menu.

Current menu:

```text
===== TOY BLOCKCHAIN MENU =====

1. Add Transaction
2. Mine Transactions
3. Request Starter Funds
4. View Blockchain
5. View Balance
6. Check Validity
7. Generate Signing Keypair
8. Import Competing Chain (Fork Resolution)
9. Save & Exit
```

---

# Project Structure

The project is organized into packages.

Example structure:

```text
toy-blockchain/
│
├── block/
│   ├── block.go
│   ├── hash.go
│   ├── mining.go
│   └── tests
│
├── blockchain/
│   ├── blockchain.go
│   ├── validation.go
│   ├── difficulty.go
│   ├── clone.go
│   ├── network.go
│   ├── reorg.go
│   └── tests
│
├── cli/
│   └── menu / CLI implementation
│
├── keys/
│   ├── key generation
│   ├── key storage
│   └── tests
│
├── ledger/
│   ├── transaction.go
│   ├── validation.go
│   ├── signing logic
│   └── tests
│
├── node/
│   ├── node.go
│   ├── server.go
│   ├── gossip.go
│   ├── sync.go
│   └── network tests
│
├── storage/
│   ├── storage.go
│   └── tests
│
├── scripts/
│   ├── start-cluster.ps1
│   └── cluster-status.ps1
│
├── chain9000.json
├── chain9001.json
├── chain9002.json
├── keys9000.json
├── keys9001.json
├── keys9002.json
├── main.go
├── go.mod
└── README.md
```

Exact filenames may vary slightly depending on the final repository cleanup.

---

# Architecture Overview

```text
                    User / Client
                          |
                          v
                    HTTP / CLI
                          |
                          v
                     Node Layer
             ___________|____________
            |           |            |
            v           v            v
          Peers      Blockchain     Keys
            |           |
            |           v
            |         Blocks
            |           |
            |           v
            +--------> Ledger
```

---

# Node Package Responsibilities

The node package handles:

* HTTP server
* HTTP endpoints
* peer management
* transaction gossip
* block gossip
* transaction de-duplication
* block de-duplication
* synchronization
* fork recovery
* concurrency protection

---

# Blockchain Package Responsibilities

The blockchain package handles:

* blockchain structure
* deterministic genesis block
* block addition
* pending transaction management
* mining
* mining rewards
* balance calculation
* available balance calculation
* chain validation
* difficulty handling
* fork resolution
* chain reorganization
* orphaned transaction recovery

---

# Block Package Responsibilities

The block package handles:

* block structure
* SHA-256 block hashing
* Merkle root calculation
* Proof-of-Work mining
* mining difficulty

---

# Ledger Package Responsibilities

The ledger package handles:

* transaction structure
* transaction validation
* Ed25519 signatures
* signature verification
* public-key-based address generation
* deterministic transaction IDs

---

# Keys Package Responsibilities

The keys package handles:

* Ed25519 keypair generation
* key storage
* key loading
* private key retrieval
* public key retrieval

---

# Storage Package Responsibilities

The storage package handles:

* saving blockchain state
* loading blockchain state
* JSON persistence
* checking whether chain files exist

---

# How to Run

## 1. Clone the Repository

```bash
git clone <repository-url>
```

Then:

```bash
cd toy-blockchain
```

---

# 2. Run a Single Node

Example:

```powershell
go run . `
  -addr 127.0.0.1:9000 `
  -chain chain9000.json `
  -keys keys9000.json
```

---

# 3. Run a Three-Node Network Manually

## Node 9000

```powershell
go run . `
  -addr 127.0.0.1:9000 `
  -peers http://127.0.0.1:9001 `
  -chain chain9000.json `
  -keys keys9000.json
```

## Node 9001

```powershell
go run . `
  -addr 127.0.0.1:9001 `
  -peers http://127.0.0.1:9000,http://127.0.0.1:9002 `
  -chain chain9001.json `
  -keys keys9001.json
```

## Node 9002

```powershell
go run . `
  -addr 127.0.0.1:9002 `
  -peers http://127.0.0.1:9001 `
  -chain chain9002.json `
  -keys keys9002.json
```

Topology:

```text
9000 <----> 9001 <----> 9002
```

---

# 4. Start the Three-Node Cluster Using a Script

Run:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\start-cluster.ps1
```

This opens three PowerShell terminals and starts:

```text
Node 9000
Node 9001
Node 9002
```

---

# 5. Check Cluster Status

Run:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\cluster-status.ps1
```

This can display:

* node height
* head hash
* peer count
* pending transaction count

---

# Synchronize the Three Nodes

If nodes start with different chain heights, synchronize them.

Example:

```powershell
Invoke-WebRequest `
    -Uri "http://127.0.0.1:9001/sync" `
    -Method POST
```

Then:

```powershell
Invoke-WebRequest `
    -Uri "http://127.0.0.1:9002/sync" `
    -Method POST
```

Check heights:

```powershell
(Invoke-WebRequest "http://127.0.0.1:9000/height").Content
(Invoke-WebRequest "http://127.0.0.1:9001/height").Content
(Invoke-WebRequest "http://127.0.0.1:9002/height").Content
```

Synchronized nodes should report the same:

```text
height
head hash
```

---

# Example Three-Node Transaction Test

Create a transaction:

```powershell
$body = @{
    sender = "alice"
    recipient = "<recipient-address>"
    amount = 4
} | ConvertTo-Json
```

Submit it only to Node 9000:

```powershell
Invoke-WebRequest `
    -Uri "http://127.0.0.1:9000/transactions" `
    -Method POST `
    -ContentType "application/json" `
    -Body $body
```

Wait briefly:

```powershell
Start-Sleep -Seconds 1
```

Check all pending pools:

```powershell
(Invoke-WebRequest "http://127.0.0.1:9000/pending").Content
(Invoke-WebRequest "http://127.0.0.1:9001/pending").Content
(Invoke-WebRequest "http://127.0.0.1:9002/pending").Content
```

The same transaction should appear on all three nodes.

---

# Duplicate Transaction Test

Submit the exact same transaction again:

```powershell
Invoke-WebRequest `
    -Uri "http://127.0.0.1:9000/transactions" `
    -Method POST `
    -ContentType "application/json" `
    -Body $body
```

The node should respond that the transaction is a duplicate.

The pending pool count should not increase.

---

# Example Block Gossip Test

Mine the transaction only on Node 9000:

```powershell
$mineBody = @{
    miner = ""
} | ConvertTo-Json
```

Then:

```powershell
Invoke-WebRequest `
    -Uri "http://127.0.0.1:9000/mine" `
    -Method POST `
    -ContentType "application/json" `
    -Body $mineBody
```

Wait briefly:

```powershell
Start-Sleep -Seconds 1
```

Then check all node heights:

```powershell
(Invoke-WebRequest "http://127.0.0.1:9000/height").Content
(Invoke-WebRequest "http://127.0.0.1:9001/height").Content
(Invoke-WebRequest "http://127.0.0.1:9002/height").Content
```

All three nodes should have the same height and head hash.

Pending pools should also become empty:

```powershell
(Invoke-WebRequest "http://127.0.0.1:9000/pending").Content
(Invoke-WebRequest "http://127.0.0.1:9001/pending").Content
(Invoke-WebRequest "http://127.0.0.1:9002/pending").Content
```

---

# Automated Tests

Run all tests:

```powershell
go test ./...
```

Run blockchain tests with verbose output:

```powershell
go test -v ./blockchain
```

Run node/network tests:

```powershell
go test -v ./node
```

---

# Race Detector

The project supports Go race detector testing.

Run:

```powershell
go test -race ./...
```

The current implementation passes the race detector without reported data races.

---

# Formatting

Format Go code using:

```powershell
gofmt -w .
```

or:

```powershell
go fmt ./...
```

---

# Build

Build all packages:

```powershell
go build ./...
```

---

# Additional Validation Commands

Run:

```powershell
go vet ./...
```

Run normal tests:

```powershell
go test ./...
```

Run race tests:

```powershell
go test -race ./...
```

---

# Tests Included

The project contains tests covering areas including:

* blockchain creation
* deterministic genesis block
* block hashing
* block mining
* mining reward
* empty-pool mining
* faucet behavior
* difficulty handling
* chain validation
* transaction validation
* Ed25519 signatures
* invalid signature rejection
* transaction ID determinism
* transaction tampering
* block tampering
* genesis tampering
* double-spend prevention
* negative-balance detection
* persistent save/load
* incoming block validation
* invalid block rejection
* pending-pool cleanup
* transaction gossip
* three-node transaction propagation
* transaction de-duplication
* block gossip
* three-node block propagation
* block de-duplication
* concurrent seen-set access
* longer-chain adoption
* shorter-chain rejection
* invalid candidate rejection
* orphaned transaction recovery
* network convergence after a fork

---

# Example Successful Network State

A correctly synchronized three-node network may look like:

```text
Node 9000
Height : 5
Head   : 0000203d...
Pending: 0

Node 9001
Height : 5
Head   : 0000203d...
Pending: 0

Node 9002
Height : 5
Head   : 0000203d...
Pending: 0
```

The identical height and head hash show that the nodes agree on the same blockchain tip.

---

# Security Concepts Demonstrated

The project demonstrates several blockchain security concepts.

```text
SHA-256
   |
   +--> Block integrity

Ed25519
   |
   +--> Transaction authentication

Public-key-derived address
   |
   +--> Sender ownership

Proof of Work
   |
   +--> Block mining

Previous Hash
   |
   +--> Blockchain linkage

Merkle Root
   |
   +--> Transaction integrity

Balance Replay
   |
   +--> Overspending prevention

Transaction IDs
   |
   +--> Duplicate transaction detection

Seen Block Hashes
   |
   +--> Duplicate block detection

Fork Resolution
   |
   +--> Network convergence

Mutexes
   |
   +--> Concurrent-state protection
```

---

# Learning Outcomes

Through this project, the following concepts were practiced:

* Go package organization
* struct-based software design
* blockchain architecture
* SHA-256 hashing
* Merkle trees / Merkle roots
* Proof-of-Work mining
* blockchain difficulty
* Ed25519 public/private key cryptography
* digital signatures
* blockchain address generation
* transaction IDs
* pending transaction pools
* balance calculation
* double-spend protection
* HTTP server development
* HTTP client communication
* distributed nodes
* peer-to-peer communication
* transaction gossip
* block gossip
* gossip de-duplication
* blockchain synchronization
* fork resolution
* blockchain reorganization
* orphaned transaction recovery
* Go goroutines
* mutexes
* race-condition detection
* persistent JSON storage
* unit testing
* integration testing
* multi-node system testing

---

# Project Status

The core networked multi-node blockchain functionality is implemented and tested.

The project has successfully demonstrated:

* multiple independent localhost nodes
* Ed25519-signed transactions
* signature verification
* transaction propagation
* transaction de-duplication
* Proof-of-Work block mining
* block propagation
* block validation
* block de-duplication
* chain synchronization
* fork resolution
* blockchain reorganization
* orphaned transaction recovery
* persistent blockchain state
* concurrency safety
* three-node blockchain convergence

---

# Limitations

This project is a learning-focused toy blockchain and is not intended for production use.

Possible future improvements include:

* dynamic peer discovery
* production wallet management
* encrypted private-key storage
* database-backed persistence
* improved chain-work calculation
* transaction fees
* configurable block size
* more advanced mempool policies
* improved mining coordination
* network authentication
* TLS communication
* stronger denial-of-service protection
* production-grade consensus mechanisms
* richer monitoring and metrics

---

# Conclusion

This project demonstrates how a simple blockchain can be extended from a single local process into a distributed multi-node network.

It combines blockchain concepts such as hashing, Proof-of-Work, digital signatures, transaction validation, and fork resolution with distributed-system concepts such as HTTP networking, gossip propagation, de-duplication, synchronization, concurrency control, persistence, and network convergence.

The implementation is designed for educational use and demonstrates the core ideas behind how independent blockchain nodes can exchange information and eventually agree on a common blockchain history.

````
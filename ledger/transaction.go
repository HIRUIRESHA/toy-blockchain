package ledger

type Transaction struct {
	Sender    string
	Recipient string
	Amount    int
	PublicKey string // hex-encoded ed25519 public key of the sender
	Signature string // hex-encoded ed25519 signature over the transaction
}

package storage

import (
	"encoding/json"
	"errors"
	"os"

	"toy-blockchain/blockchain"
)

func Save(bc *blockchain.Blockchain, path string) error {
	data, err := json.MarshalIndent(bc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Load reads a Blockchain back from path.
func Load(path string) (*blockchain.Blockchain, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var bc blockchain.Blockchain
	if err := json.Unmarshal(data, &bc); err != nil {
		return nil, err
	}
	return &bc, nil
}

func Exists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

var ErrNotFound = os.ErrNotExist

func IsNotFound(err error) bool {
	return errors.Is(err, os.ErrNotExist)
}

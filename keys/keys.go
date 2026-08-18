package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
)

type onDiskStore struct {
	Public  map[string]string `json:"public"`
	Private map[string]string `json:"private"`
}

type Store struct {
	path    string
	public  map[string]string
	private map[string]ed25519.PrivateKey
}

func NewEmpty(path string) *Store {
	return &Store{
		path:    path,
		public:  map[string]string{},
		private: map[string]ed25519.PrivateKey{},
	}
}

func Load(path string) (*Store, error) {
	s := &Store{
		path:    path,
		public:  map[string]string{},
		private: map[string]ed25519.PrivateKey{},
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}

	var disk onDiskStore
	if err := json.Unmarshal(data, &disk); err != nil {
		return nil, err
	}

	if disk.Public != nil {
		s.public = disk.Public
	}
	for user, hexKey := range disk.Private {
		raw, err := hex.DecodeString(hexKey)
		if err != nil || len(raw) != ed25519.PrivateKeySize {
			continue // skip anything corrupted rather than fail the whole load
		}
		s.private[user] = ed25519.PrivateKey(raw)
	}

	return s, nil
}

// Save writes the keystore back to disk.
func (s *Store) Save() error {
	disk := onDiskStore{
		Public:  s.public,
		Private: map[string]string{},
	}
	for user, priv := range s.private {
		disk.Private[user] = hex.EncodeToString(priv)
	}

	data, err := json.MarshalIndent(disk, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0600)
}

func (s *Store) Generate(user string) error {
	if _, exists := s.public[user]; exists {
		return errors.New("a keypair already exists for this user")
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}

	s.public[user] = hex.EncodeToString(pub)
	s.private[user] = priv
	return nil
}

// PrivateKey returns user's private key, if one has been generated.
func (s *Store) PrivateKey(user string) (ed25519.PrivateKey, bool) {
	priv, ok := s.private[user]
	return priv, ok
}

// HasKey reports whether user has a keypair in this store.
func (s *Store) HasKey(user string) bool {
	_, ok := s.public[user]
	return ok
}

func (s *Store) PublicKey(user string) (ed25519.PublicKey, bool) {
	encoded, ok := s.public[user]
	if !ok {
		return nil, false
	}

	raw, err := hex.DecodeString(encoded)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, false
	}

	return ed25519.PublicKey(raw), true
}

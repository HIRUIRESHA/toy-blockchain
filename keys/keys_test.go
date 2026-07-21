package keys

import (
	"path/filepath"
	"testing"
)

func TestGenerateThenPrivateKeyRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys.json")
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.Generate("Alice"); err != nil {
		t.Fatal(err)
	}

	if !s.HasKey("Alice") {
		t.Error("expected Alice to have a key after Generate")
	}

	if _, ok := s.PrivateKey("Alice"); !ok {
		t.Error("expected to retrieve Alice's private key")
	}
}

func TestGenerateTwiceFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys.json")
	s, _ := Load(path)

	if err := s.Generate("Alice"); err != nil {
		t.Fatal(err)
	}
	if err := s.Generate("Alice"); err == nil {
		t.Error("generating a second keypair for the same user should fail")
	}
}

func TestSaveAndReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys.json")
	s, _ := Load(path)
	_ = s.Generate("Alice")

	if err := s.Save(); err != nil {
		t.Fatal(err)
	}

	reloaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	privBefore, _ := s.PrivateKey("Alice")
	privAfter, ok := reloaded.PrivateKey("Alice")
	if !ok {
		t.Fatal("expected Alice's key to survive a save/reload cycle")
	}
	if privBefore.Equal(privAfter) == false {
		t.Error("reloaded private key should match the original")
	}
}

func TestLoadMissingFileGivesEmptyStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does-not-exist.json")
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.HasKey("Alice") {
		t.Error("a freshly loaded, nonexistent keystore should have no keys")
	}
}

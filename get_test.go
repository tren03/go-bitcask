package bitcask

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func openSeeded(t *testing.T, parts ...[]byte) *Store {
	t.Helper()
	dir := t.TempDir()
	cfg, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	storeDir := filepath.Join(dir, "bitcask")
	if err := os.MkdirAll(storeDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	var data []byte
	for _, p := range parts {
		data = append(data, p...)
	}
	if err := os.WriteFile(filepath.Join(storeDir, "seed.data"), data, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	s, err := Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(s.closeAll)
	return s
}

func TestGetReturnsLatestValue(t *testing.T) {
	s := openSeeded(t, put(1, "alpha", "one"), put(2, "alpha", "uno"))
	got, err := s.Get("alpha")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if string(got) != "uno" {
		t.Errorf("Get = %q, want \"uno\"", got)
	}
}

func TestGetDeletedKeyIsNotFound(t *testing.T) {
	s := openSeeded(t, put(1, "beta", "two"), del(2, "beta"))
	if _, err := s.Get("beta"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get error = %v, want ErrNotFound", err)
	}
}

func TestGetUnknownKeyIsNotFound(t *testing.T) {
	s := openSeeded(t, put(1, "alpha", "one"))
	if _, err := s.Get("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get error = %v, want ErrNotFound", err)
	}
}

func TestGetMissingFileIsNotNotFound(t *testing.T) {
	s := openSeeded(t, put(1, "alpha", "one"))
	s.keydir["gone"] = keydirEntry{fileID: "nope", valuePos: 0, valueSize: 1}
	_, err := s.Get("gone")
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("Get error = %v, want a read error that is not ErrNotFound", err)
	}
}

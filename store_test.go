package bitcask

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenEmptyDirCreatesActiveFile(t *testing.T) {
	cfg, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	s, err := Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(s.closeAll)

	if s.active == nil || len(s.files) != 1 || s.files[s.active.id] != s.active {
		t.Fatalf("active = %+v, files = %v; want one active file", s.active, s.files)
	}
	if len(s.keydir) != 0 || s.nextSeq != 0 {
		t.Errorf("keydir size %d, nextSeq %d; want empty store", len(s.keydir), s.nextSeq)
	}
	if _, err := os.Stat(filepath.Join(cfg.dataDir, "bitcask", s.active.id+".data")); err != nil {
		t.Errorf("active file not on disk: %v", err)
	}
}

func TestOpenRebuildsKeydirFromDataFiles(t *testing.T) {
	dir := t.TempDir()
	cfg, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	storeDir := filepath.Join(dir, "bitcask")
	if err := os.MkdirAll(storeDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	data := append(append(put(1, "a", "x"), put(2, "b", "y")...), del(3, "b")...)
	if err := os.WriteFile(filepath.Join(storeDir, "seed.data"), data, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	s, err := Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(s.closeAll)

	if e, ok := s.keydir["a"]; !ok || e.fileID != "seed" || e.sequence != 1 {
		t.Errorf("keydir[a] = %+v, %v; want sequence 1 in seed", e, ok)
	}
	if _, ok := s.keydir["b"]; ok {
		t.Errorf("keydir[b] present after tombstone")
	}
	if s.nextSeq != 4 {
		t.Errorf("nextSeq = %d, want 4", s.nextSeq)
	}
	if s.active.id != "seed" {
		t.Errorf("active = %q, want the newest existing file seed", s.active.id)
	}
}

package bitcask

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	cfg, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return &Store{config: cfg, keydir: make(map[string]keydirEntry)}
}

func testDataFile(t *testing.T, parts ...[]byte) *dataFile {
	t.Helper()
	var buf []byte
	for _, p := range parts {
		buf = append(buf, p...)
	}
	path := filepath.Join(t.TempDir(), "f.data")
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { f.Close() })
	return &dataFile{id: "f", file: f, size: int64(len(buf))}
}

func put(seq uint64, key, value string) []byte {
	return record{sequence: seq, key: []byte(key), value: []byte(value)}.encode()
}

func del(seq uint64, key string) []byte {
	return record{sequence: seq, tombstone: true, key: []byte(key)}.encode()
}

func TestScanNewestSequenceWins(t *testing.T) {
	s := testStore(t)
	df := testDataFile(t, put(1, "a", "x"), put(3, "a", "y"), put(2, "a", "z"))
	if _, err := s.scanDataFile(df, map[string]uint64{}); err != nil {
		t.Fatalf("scan: %v", err)
	}
	e, ok := s.keydir["a"]
	if !ok || e.sequence != 3 {
		t.Fatalf("keydir[a] = %+v, want sequence 3", e)
	}
	got := make([]byte, e.valueSize)
	if _, err := df.file.ReadAt(got, e.valuePos); err != nil || !bytes.Equal(got, []byte("y")) {
		t.Errorf("value at position = %q, %v; want \"y\"", got, err)
	}
}

func TestScanTombstoneRemovesKey(t *testing.T) {
	s := testStore(t)
	df := testDataFile(t, put(1, "a", "x"), del(2, "a"))
	if _, err := s.scanDataFile(df, map[string]uint64{}); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if _, ok := s.keydir["a"]; ok {
		t.Error("key still present after newer tombstone")
	}
}

func TestScanOlderLiveRecordStaysDeadAfterTombstone(t *testing.T) {
	s := testStore(t)
	df := testDataFile(t, del(5, "a"), put(3, "a", "x"))
	if _, err := s.scanDataFile(df, map[string]uint64{}); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if _, ok := s.keydir["a"]; ok {
		t.Error("older live record resurrected a deleted key")
	}
}

func TestScanStopsAtTornTail(t *testing.T) {
	s := testStore(t)
	first := put(1, "a", "x")
	second := put(2, "b", "yy")
	df := testDataFile(t, first, second[:10])
	end, err := s.scanDataFile(df, map[string]uint64{})
	if !errors.Is(err, ErrShortRecord) {
		t.Fatalf("err = %v, want ErrShortRecord", err)
	}
	if end != int64(len(first)) {
		t.Errorf("last good end = %d, want %d", end, len(first))
	}
	if _, ok := s.keydir["a"]; !ok {
		t.Error("record before the torn tail was not applied")
	}
}

func TestScanStopsAtCorruptRecord(t *testing.T) {
	s := testStore(t)
	first := put(1, "a", "x")
	second := put(2, "b", "yy")
	second[len(second)-1] ^= 0xFF
	df := testDataFile(t, first, second)
	end, err := s.scanDataFile(df, map[string]uint64{})
	if !errors.Is(err, ErrCorruptRecord) {
		t.Fatalf("err = %v, want ErrCorruptRecord", err)
	}
	if end != int64(len(first)) {
		t.Errorf("last good end = %d, want %d", end, len(first))
	}
}

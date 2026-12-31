package bitcask

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
)

type Store struct {
	config  Config
	mu      sync.RWMutex
	keydir  map[string]keydirEntry
	files   map[string]*dataFile
	active  *dataFile
	lock    *os.File
	nextSeq uint64
}

func Open(cfg Config) (*Store, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	dir := filepath.Join(cfg.dataDir, "bitcask")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("bitcask: create store directory: %w", err)
	}

	lock, err := os.OpenFile(filepath.Join(dir, "LOCK"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("bitcask: open lock file: %w", err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		return nil, fmt.Errorf("bitcask: store is locked by another process: %w", err)
	}

	return &Store{
		config: cfg,
		keydir: make(map[string]keydirEntry),
		files:  make(map[string]*dataFile),
		lock:   lock,
	}, nil
}

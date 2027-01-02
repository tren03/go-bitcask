package bitcask

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("bitcask: key not found")

const maxGetAttempts = 3

type Store struct {
	config     Config
	dir        string
	mu         sync.RWMutex
	keydir     map[string]keydirEntry
	files      map[string]*dataFile
	active     *dataFile
	lock       *os.File
	nextSeq    uint64
	requests   chan putRequest
	quit       chan struct{}
	writerDone chan struct{}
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

	s := &Store{
		config: cfg,
		dir:    dir,
		keydir: make(map[string]keydirEntry),
		files:  make(map[string]*dataFile),
		lock:   lock,
	}
	if err := s.loadDataFiles(dir); err != nil {
		s.closeAll()
		return nil, err
	}
	s.requests = make(chan putRequest)
	s.quit = make(chan struct{})
	s.writerDone = make(chan struct{})
	go s.runWriter()
	return s, nil
}

func (s *Store) loadDataFiles(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("bitcask: list store directory: %w", err)
	}

	var newest *dataFile
	var newestModTime time.Time
	for _, entry := range entries {
		id, isData := strings.CutSuffix(entry.Name(), ".data")
		if !isData || entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("bitcask: stat data file %s: %w", id, err)
		}
		file, err := os.OpenFile(filepath.Join(dir, entry.Name()), os.O_RDWR, 0)
		if err != nil {
			return fmt.Errorf("bitcask: open data file %s: %w", id, err)
		}
		df := &dataFile{id: id, file: file, size: info.Size()}
		s.files[id] = df
		if newest == nil || info.ModTime().After(newestModTime) {
			newest, newestModTime = df, info.ModTime()
		}
	}

	deletedAt := make(map[string]uint64)
	for _, df := range s.files {
		if _, err := s.scanDataFile(df, deletedAt); err != nil {
			return fmt.Errorf("bitcask: scan data file %s: %w", df.id, err)
		}
	}

	if newest == nil {
		created, err := createDataFile(dir)
		if err != nil {
			return err
		}
		newest = created
		s.files[created.id] = newest
	}
	s.active = newest
	fmt.Println("keydir obj", s.keydir)
	return nil
}

func createDataFile(dir string) (*dataFile, error) {
	id := uuid.NewString()
	file, err := os.OpenFile(
		filepath.Join(dir, id+".data"),
		os.O_CREATE|os.O_EXCL|os.O_RDWR,
		0o644,
	)
	if err != nil {
		return nil, fmt.Errorf("bitcask: create data file: %w", err)
	}
	return &dataFile{id: id, file: file}, nil
}

func (s *Store) Close() {
	close(s.quit)
	<-s.writerDone
	s.closeAll()
}

func (s *Store) closeAll() {
	for _, df := range s.files {
		df.file.Close()
	}
	s.lock.Close()
}

func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	var lastErr error
	for range maxGetAttempts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		s.mu.RLock()
		entry, ok := s.keydir[key]
		if !ok {
			s.mu.RUnlock()
			return nil, ErrNotFound
		}
		df, ok := s.files[entry.fileID]
		s.mu.RUnlock()
		if !ok {
			lastErr = fmt.Errorf("bitcask: data file %s not open", entry.fileID)
			continue
		}
		value := make([]byte, entry.valueSize)
		if _, err := df.file.ReadAt(value, entry.valuePos); err != nil {
			lastErr = err
			continue
		}
		return value, nil
	}
	return nil, fmt.Errorf("bitcask: read failed after %d attempts: %w", maxGetAttempts, lastErr)
}

func (s *Store) scanDataFile(df *dataFile, dead map[string]uint64) (int64, error) {
	maxRecord := int64(recordHeaderSize) + int64(s.config.maxKeySize) + int64(s.config.maxValueSize)
	r := bufio.NewReader(io.NewSectionReader(df.file, 0, df.size))
	hdr := make([]byte, recordHeaderSize)
	var offset int64
	for {
		_, err := io.ReadFull(r, hdr)
		if errors.Is(err, io.EOF) {
			return offset, nil
		}
		if err != nil {
			return offset, shortOrErr(err)
		}
		keySize := int64(binary.BigEndian.Uint32(hdr[17:21]))
		valueSize := int64(binary.BigEndian.Uint32(hdr[21:25]))
		total := int64(recordHeaderSize) + keySize + valueSize
		if total > maxRecord {
			return offset, ErrCorruptRecord
		}
		buf := make([]byte, total)
		copy(buf, hdr)
		if _, err := io.ReadFull(r, buf[recordHeaderSize:]); err != nil {
			return offset, shortOrErr(err)
		}
		rec, n, err := decodeRecord(buf)
		if err != nil {
			return offset, err
		}
		s.apply(rec, df.id, offset, dead)
		offset += int64(n)
	}
}

func (s *Store) apply(rec record, fileID string, offset int64, deletedAt map[string]uint64) {
	if rec.sequence >= s.nextSeq {
		s.nextSeq = rec.sequence + 1
	}
	key := string(rec.key)
	current, hasCurrent := s.keydir[key]
	if rec.tombstone {
		latestDelete, hasDelete := deletedAt[key]
		if !hasDelete || rec.sequence > latestDelete {
			deletedAt[key] = rec.sequence
		}
		if hasCurrent && current.sequence < rec.sequence {
			delete(s.keydir, key)
		}
		return
	}
	if latestDelete, ok := deletedAt[key]; ok && rec.sequence <= latestDelete {
		return
	}
	if hasCurrent && current.sequence >= rec.sequence {
		return
	}
	s.keydir[key] = keydirEntry{
		fileID:    fileID,
		valuePos:  offset + int64(recordHeaderSize+len(rec.key)),
		valueSize: len(rec.value),
		timestamp: rec.timestamp,
		sequence:  rec.sequence,
	}
}

func shortOrErr(err error) error {
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return ErrShortRecord
	}
	return err
}

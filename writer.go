package bitcask

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"
)

var (
	ErrEmptyKey      = errors.New("bitcask: key is empty")
	ErrKeyTooLarge   = errors.New("bitcask: key exceeds max key size")
	ErrValueTooLarge = errors.New("bitcask: value exceeds max value size")
	ErrClosed        = errors.New("bitcask: store is closed")
)

type putRequest struct {
	key   string
	value []byte
	reply chan error
}

func (s *Store) Put(ctx context.Context, key string, value []byte) error {
	switch {
	case len(key) == 0:
		return ErrEmptyKey
	case len(key) > s.config.maxKeySize:
		return ErrKeyTooLarge
	case len(value) > s.config.maxValueSize:
		return ErrValueTooLarge
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	reply := make(chan error, 1)
	select {
	case s.requests <- putRequest{key: key, value: value, reply: reply}:
	case <-ctx.Done():
		return ctx.Err()
	case <-s.quit:
		return ErrClosed
	}
	return <-reply
}

func (s *Store) runWriter() {
	defer close(s.writerDone)
	for {
		select {
		case req := <-s.requests:
			fmt.Println("pulling val outside the chan, ", req)
			req.reply <- s.handlePut(req)
		case <-s.quit:
			return
		}
	}
}

func (s *Store) handlePut(req putRequest) error {
	rec := record{
		timestamp: uint32(time.Now().Unix()),
		sequence:  s.nextSeq,
		key:       []byte(req.key),
		value:     req.value,
	}
	data := rec.encode()

	target := s.active
	offset := target.size
	var rotated *dataFile
	if offset+int64(len(data)) > s.config.maxFileSize {
		next, err := createDataFile(s.dir)
		if err != nil {
			return err
		}
		rotated, target, offset = next, next, 0
	}

	if err := appendRecord(target, data, offset, s.config.syncOnPut); err != nil {
		if rotated != nil {
			rotated.file.Close()
			os.Remove(rotated.file.Name())
		}
		return err
	}

	entry := keydirEntry{
		fileID:    target.id,
		valuePos:  offset + int64(recordHeaderSize+len(req.key)),
		valueSize: len(req.value),
		timestamp: rec.timestamp,
		sequence:  rec.sequence,
	}
	s.mu.Lock()
	if rotated != nil {
		s.files[rotated.id] = rotated
	}
	s.keydir[req.key] = entry
	s.mu.Unlock()

	target.size = offset + int64(len(data))
	s.active = target
	s.nextSeq++
	return nil
}

func appendRecord(df *dataFile, data []byte, offset int64, sync bool) error {
	if _, err := df.file.WriteAt(data, offset); err != nil {
		return fmt.Errorf("bitcask: write record: %w", err)
	}
	if sync {
		if err := df.file.Sync(); err != nil {
			return fmt.Errorf("bitcask: sync data file: %w", err)
		}
	}
	return nil
}

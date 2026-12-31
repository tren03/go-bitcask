package bitcask

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
)

const flagTombstone byte = 1

var (
	ErrShortRecord   = errors.New("bitcask: record truncated")
	ErrCorruptRecord = errors.New("bitcask: record checksum mismatch")
)

type record struct {
	timestamp uint32
	sequence  uint64
	tombstone bool
	key       []byte
	value     []byte
}

func (r record) encode() []byte {
	buf := make([]byte, recordHeaderSize+len(r.key)+len(r.value))
	binary.BigEndian.PutUint32(buf[4:8], r.timestamp)
	binary.BigEndian.PutUint64(buf[8:16], r.sequence)
	if r.tombstone {
		buf[16] = flagTombstone
	}
	binary.BigEndian.PutUint32(buf[17:21], uint32(len(r.key)))
	binary.BigEndian.PutUint32(buf[21:25], uint32(len(r.value)))
	copy(buf[recordHeaderSize:], r.key)
	copy(buf[recordHeaderSize+len(r.key):], r.value)
	binary.BigEndian.PutUint32(buf[0:4], crc32.ChecksumIEEE(buf[4:]))
	return buf
}

func decodeRecord(buf []byte) (record, int, error) {
	if len(buf) < recordHeaderSize {
		return record{}, 0, ErrShortRecord
	}
	keySize := int64(binary.BigEndian.Uint32(buf[17:21]))
	valueSize := int64(binary.BigEndian.Uint32(buf[21:25]))
	total := int64(recordHeaderSize) + keySize + valueSize
	if int64(len(buf)) < total {
		return record{}, 0, ErrShortRecord
	}
	n := int(total)
	if crc32.ChecksumIEEE(buf[4:n]) != binary.BigEndian.Uint32(buf[0:4]) {
		return record{}, 0, ErrCorruptRecord
	}
	keyEnd := recordHeaderSize + int(keySize)
	r := record{
		timestamp: binary.BigEndian.Uint32(buf[4:8]),
		sequence:  binary.BigEndian.Uint64(buf[8:16]),
		tombstone: buf[16]&flagTombstone != 0,
		key:       bytes.Clone(buf[recordHeaderSize:keyEnd]),
		value:     bytes.Clone(buf[keyEnd:n]),
	}
	return r, n, nil
}

package bitcask

import (
	"bytes"
	"errors"
	"testing"
)

func TestRecordRoundTrip(t *testing.T) {
	in := record{timestamp: 42, sequence: 7, key: []byte("a"), value: []byte("hello")}
	buf := in.encode()
	out, n, err := decodeRecord(buf)
	if err != nil {
		t.Fatalf("decodeRecord: %v", err)
	}
	if n != len(buf) {
		t.Errorf("consumed %d bytes, want %d", n, len(buf))
	}
	if out.timestamp != in.timestamp || out.sequence != in.sequence || out.tombstone != in.tombstone {
		t.Errorf("header mismatch: got %+v, want %+v", out, in)
	}
	if !bytes.Equal(out.key, in.key) || !bytes.Equal(out.value, in.value) {
		t.Errorf("payload mismatch: got %q/%q", out.key, out.value)
	}
}

func TestTombstoneRoundTrip(t *testing.T) {
	in := record{sequence: 9, tombstone: true, key: []byte("a")}
	out, _, err := decodeRecord(in.encode())
	if err != nil {
		t.Fatalf("decodeRecord: %v", err)
	}
	if !out.tombstone || len(out.value) != 0 || !bytes.Equal(out.key, in.key) {
		t.Errorf("tombstone decoded as %+v", out)
	}
}

func TestDecodeConsecutiveRecords(t *testing.T) {
	first := record{sequence: 1, key: []byte("a"), value: []byte("1")}
	second := record{sequence: 2, key: []byte("bb"), value: []byte("22")}
	buf := append(first.encode(), second.encode()...)

	got, n, err := decodeRecord(buf)
	if err != nil || got.sequence != 1 {
		t.Fatalf("first record: %+v, %v", got, err)
	}
	got, _, err = decodeRecord(buf[n:])
	if err != nil || got.sequence != 2 || !bytes.Equal(got.key, []byte("bb")) {
		t.Fatalf("second record: %+v, %v", got, err)
	}
}

func TestDecodeRejectsTruncatedRecord(t *testing.T) {
	buf := record{sequence: 1, key: []byte("key"), value: []byte("value")}.encode()
	for n := 0; n < len(buf); n++ {
		if _, _, err := decodeRecord(buf[:n]); !errors.Is(err, ErrShortRecord) {
			t.Fatalf("prefix of %d bytes: err = %v, want ErrShortRecord", n, err)
		}
	}
}

func TestDecodeRejectsAnyFlippedByte(t *testing.T) {
	buf := record{sequence: 1, key: []byte("key"), value: []byte("value")}.encode()
	for i := range buf {
		c := bytes.Clone(buf)
		c[i] ^= 0xFF
		if _, _, err := decodeRecord(c); err == nil {
			t.Errorf("flipped byte %d decoded without error", i)
		}
	}
}

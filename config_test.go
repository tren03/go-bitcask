package bitcask

import (
	"math"
	"testing"
)

func TestNewDefaults(t *testing.T) {
	c, err := New("/tmp/x")
	if err != nil {
		t.Fatalf("New with defaults: %v", err)
	}
	if c.dataDir != "/tmp/x" {
		t.Errorf("dataDir = %q", c.dataDir)
	}
	if c.maxFileSize != defaultMaxFileSize {
		t.Errorf("maxFileSize = %d, want %d", c.maxFileSize, defaultMaxFileSize)
	}
	if c.maxKeySize != defaultMaxKeySize {
		t.Errorf("maxKeySize = %d, want %d", c.maxKeySize, defaultMaxKeySize)
	}
	if c.maxValueSize != defaultMaxValueSize {
		t.Errorf("maxValueSize = %d, want %d", c.maxValueSize, defaultMaxValueSize)
	}
	if c.syncOnPut != defaultSyncOnPut {
		t.Errorf("syncOnPut = %v, want %v", c.syncOnPut, defaultSyncOnPut)
	}
}

func TestNewOptionsOverrideDefaults(t *testing.T) {
	c, err := New("/tmp/x",
		WithMaxFileSize(1<<30),
		WithMaxKeySize(512),
		WithMaxValueSize(4096),
		WithSyncOnPut(false),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c.maxFileSize != 1<<30 || c.maxKeySize != 512 || c.maxValueSize != 4096 || c.syncOnPut {
		t.Errorf("options not applied: %+v", c)
	}
}

func TestNewRejectsEmptyDataDir(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Error("expected error for empty data directory")
	}
}

func TestNewRejectsNonPositiveSizes(t *testing.T) {
	cases := map[string]Option{
		"key size":   WithMaxKeySize(0),
		"value size": WithMaxValueSize(-1),
		"file size":  WithMaxFileSize(0),
	}
	for name, opt := range cases {
		if _, err := New("/tmp/x", opt); err == nil {
			t.Errorf("expected error for non-positive %s", name)
		}
	}
}

func TestNewRejectsSizesThatDoNotFitRecordFields(t *testing.T) {
	if _, err := New("/tmp/x", WithMaxKeySize(math.MaxUint32+1), WithMaxFileSize(1<<40)); err == nil {
		t.Error("expected error for key size above 4 bytes")
	}
	if _, err := New("/tmp/x", WithMaxValueSize(math.MaxUint32+1), WithMaxFileSize(1<<40)); err == nil {
		t.Error("expected error for value size above 4 bytes")
	}
}

func TestNewRejectsFileSmallerThanTwoMaxRecords(t *testing.T) {
	if _, err := New("/tmp/x", WithMaxFileSize(1<<20)); err == nil {
		t.Error("expected error when max file size is smaller than two max records")
	}
}

func TestNewAcceptsFileExactlyTwoMaxRecords(t *testing.T) {
	maxRecord := int64(recordHeaderSize + 512 + 4096)
	if _, err := New("/tmp/x",
		WithMaxKeySize(512),
		WithMaxValueSize(4096),
		WithMaxFileSize(2*maxRecord),
	); err != nil {
		t.Errorf("unexpected error at the boundary: %v", err)
	}
}

package bitcask

import (
	"context"
	"errors"
	"testing"
)

func emptyStore(t *testing.T, opts ...Option) *Store {
	t.Helper()
	cfg, err := New(t.TempDir(), opts...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	s, err := Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(s.closeAll)
	return s
}

func TestPutThenGet(t *testing.T) {
	s := emptyStore(t)
	if err := s.Put(context.Background(), "alpha", []byte("one")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	got, err := s.Get(context.Background(), "alpha")
	if err != nil || string(got) != "one" {
		t.Errorf("Get = %q, %v; want \"one\"", got, err)
	}
}

func TestPutOverwriteKeepsLatestValue(t *testing.T) {
	s := emptyStore(t)
	ctx := context.Background()
	if err := s.Put(ctx, "alpha", []byte("one")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if err := s.Put(ctx, "alpha", []byte("uno")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	got, err := s.Get(ctx, "alpha")
	if err != nil || string(got) != "uno" {
		t.Errorf("Get = %q, %v; want \"uno\"", got, err)
	}
	if s.nextSeq != 2 {
		t.Errorf("nextSeq = %d, want 2", s.nextSeq)
	}
}

func TestPutAfterCloseReturnsErrClosed(t *testing.T) {
	cfg, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	s, err := Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	s.Close()
	if err := s.Put(context.Background(), "alpha", []byte("one")); !errors.Is(err, ErrClosed) {
		t.Errorf("Put after Close = %v, want ErrClosed", err)
	}
}

func TestPutRejectsBadKeyOrValue(t *testing.T) {
	s := emptyStore(t, WithMaxKeySize(4), WithMaxValueSize(4))
	ctx := context.Background()
	if err := s.Put(ctx, "", []byte("x")); !errors.Is(err, ErrEmptyKey) {
		t.Errorf("empty key error = %v, want ErrEmptyKey", err)
	}
	if err := s.Put(ctx, "abcde", []byte("x")); !errors.Is(err, ErrKeyTooLarge) {
		t.Errorf("long key error = %v, want ErrKeyTooLarge", err)
	}
	if err := s.Put(ctx, "a", []byte("12345")); !errors.Is(err, ErrValueTooLarge) {
		t.Errorf("long value error = %v, want ErrValueTooLarge", err)
	}
}

func TestPutRotatesWhenActiveFileIsFull(t *testing.T) {
	s := emptyStore(t, WithMaxKeySize(8), WithMaxValueSize(8), WithMaxFileSize(100))
	ctx := context.Background()
	first := s.active.id
	for _, key := range []string{"k1", "k2", "k3", "k4"} {
		if err := s.Put(ctx, key, []byte("vvv")); err != nil {
			t.Fatalf("Put %s: %v", key, err)
		}
	}
	if len(s.files) != 2 {
		t.Errorf("files = %d, want 2 after rotation", len(s.files))
	}
	if s.active.id == first {
		t.Errorf("active file did not change after rotation")
	}
	for _, key := range []string{"k1", "k2", "k3", "k4"} {
		got, err := s.Get(ctx, key)
		if err != nil || string(got) != "vvv" {
			t.Errorf("Get %s = %q, %v; want \"vvv\"", key, got, err)
		}
	}
}

func TestPutCancelledContextReturnsContextError(t *testing.T) {
	s := openSeeded(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.Put(ctx, "alpha", []byte("one")); !errors.Is(err, context.Canceled) {
		t.Errorf("Put error = %v, want context.Canceled", err)
	}
}

package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestPutThenGetAcrossRuns(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer

	if code := run(dir, []string{"put", "alpha", "one"}, &stdout, &stderr); code != 0 {
		t.Fatalf("put exit = %d, stderr = %q", code, stderr.String())
	}

	stdout.Reset()
	if code := run(dir, []string{"get", "alpha"}, &stdout, &stderr); code != 0 {
		t.Fatalf("get exit = %d, stderr = %q", code, stderr.String())
	}
	if got := strings.TrimSpace(stdout.String()); got != "one" {
		t.Errorf("get output = %q, want \"one\"", got)
	}
}

func TestGetMissingKeyExitsOne(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(t.TempDir(), []string{"get", "nope"}, &stdout, &stderr); code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "not found") {
		t.Errorf("stderr = %q, want a not-found message", stderr.String())
	}
}

func TestBadUsageExitsTwo(t *testing.T) {
	for _, args := range [][]string{nil, {"delete", "x"}, {"put", "onlykey"}, {"get"}} {
		var stdout, stderr bytes.Buffer
		if code := run(t.TempDir(), args, &stdout, &stderr); code != 2 {
			t.Errorf("args %v: exit = %d, want 2", args, code)
		}
	}
}

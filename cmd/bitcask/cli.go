package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/tren03/go-bitcask"
)

const usage = "usage:\n  bitcask put <key> <value>\n  bitcask get <key>\n"

func run(dataDir string, args []string, stdout, stderr io.Writer) int {
	if !validUsage(args) {
		fmt.Fprint(stderr, usage)
		return 2
	}

	cfg, err := bitcask.New(dataDir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	store, err := bitcask.Open(cfg)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer store.Close()

	ctx := context.Background()
	if args[0] == "put" {
		if err := store.Put(ctx, args[1], []byte(args[2])); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}

	value, err := store.Get(ctx, args[1])
	if errors.Is(err, bitcask.ErrNotFound) {
		fmt.Fprintf(stderr, "%s: not found\n", args[1])
		return 1
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, string(value))
	return 0
}

func validUsage(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "put":
		return len(args) == 3
	case "get":
		return len(args) == 2
	}
	return false
}

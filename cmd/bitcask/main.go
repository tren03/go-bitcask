package main

import (
	"context"
	"fmt"
	"os"

	"github.com/tren03/go-bitcask"
)

func main() {
	dataDir := os.Getenv("BITCASK_DATA_DIR")
	if dataDir == "" {
		panic("no directory provided for bitcask")
	}

	cfg, err := bitcask.New(dataDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	store, err := bitcask.Open(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, key := range []string{"alpha", "beta"} {
		value, err := store.Get(context.Background(), key)
		if err != nil {
			fmt.Fprintf(os.Stderr, "get %s: %v\n", key, err)
			continue
		}
		fmt.Printf("%s = %s\n", key, value)
	}

	if err := store.Put(context.Background(), "gamma", []byte("three")); err != nil {
		fmt.Fprintln(os.Stderr, "put gamma:", err)
		os.Exit(1)
	}
}

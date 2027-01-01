package main

import (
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

	if _, err := bitcask.Open(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("go-bitcask: store opened in", dataDir)
}

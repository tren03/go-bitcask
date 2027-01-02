package main

import "os"

func main() {
	dataDir := os.Getenv("BITCASK_DATA_DIR")
	if dataDir == "" {
		panic("no directory provided for bitcask")
	}
	os.Exit(run(dataDir, os.Args[1:], os.Stdout, os.Stderr))
}

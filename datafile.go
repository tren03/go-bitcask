package bitcask

import "os"

type dataFile struct {
	id   string
	file *os.File
	size int64
}

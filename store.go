package bitcask

import (
	"os"
	"sync"
)

type Store struct {
	config  Config
	mu      sync.RWMutex
	keydir  map[string]keydirEntry
	files   map[string]*dataFile
	active  *dataFile
	lock    *os.File
	nextSeq uint64
}

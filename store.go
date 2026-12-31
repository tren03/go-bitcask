package bitcask

import "sync"

type Store struct {
	config Config
	mu     sync.RWMutex
	keydir map[string]keydirEntry
}

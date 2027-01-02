package bitcask

import (
	"context"
	"fmt"
)

type putRequest struct {
	key   string
	value []byte
	reply chan error
}

func (s *Store) Put(ctx context.Context, key string, value []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	reply := make(chan error, 1)
	select {
	case s.requests <- putRequest{key: key, value: value, reply: reply}:
	case <-ctx.Done():
		return ctx.Err()
	}
	return <-reply
}

func (s *Store) runWriter() {
	for req := range s.requests {
		fmt.Println("pulling val outside the chan, ", req)
		req.reply <- s.handlePut(req)
	}
}

func (s *Store) handlePut(req putRequest) error {
	fmt.Printf("we are inside put key=%q value=%q\n", req.key, req.value)
	return nil
}

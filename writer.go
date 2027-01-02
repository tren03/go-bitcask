package bitcask

import "errors"

type putRequest struct {
	key   string
	value []byte
	reply chan error
}

var errPutNotImplemented = errors.New("bitcask: put not implemented")

func (s *Store) Put(key string, value []byte) error {
	reply := make(chan error, 1)
	s.requests <- putRequest{key: key, value: value, reply: reply}
	return <-reply
}

func (s *Store) runWriter() {
	for req := range s.requests {
		req.reply <- s.handlePut(req)
	}
}

func (s *Store) handlePut(req putRequest) error {
	return errPutNotImplemented
}

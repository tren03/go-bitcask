# go-bitcask

A Go implementation of the Bitcask storage model: an append-only log of
records on disk, with an in-memory hash table (the "keydir") that maps each
key to the location of its latest value.

Based on the paper *Bitcask: A Log-Structured Hash Table for Fast Key/Value
Data* (https://riak.com/assets/bitcask-intro.pdf).

## Status

Early work in progress. The package currently contains only the package
documentation; the store is being built in parts.

## Development

```sh
go test ./...
go vet ./...
```

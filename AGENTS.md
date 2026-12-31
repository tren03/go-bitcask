# AGENTS.md

Instructions for AI agents working in this repository.

## Project

go-bitcask is a Go implementation of the Bitcask storage model from the paper
"Bitcask: A Log-Structured Hash Table for Fast Key/Value Data" (Sheehy and Smith,
Basho, 2010). It is an embedded key/value library: applications import the
package and call its functions in-process. There is no server or network layer.

Module: `github.com/tren03/go-bitcask`. Go 1.24.5.

## Layout

- Root `bitcask` package: the core library. Keep the public surface small.
- `cmd/bitcask`: thin command-line entry point. It imports the core. The core never imports `cmd`.
- `Makefile`: `build`, `run`, `test`, `vet`, `clean`. Binaries go to `bin/`, which is git-ignored.

Keep the core independent of how it is used. Configuration comes in through
values, not environment variables. Environment reading belongs to the caller.

## Design decisions so far

- Config: `New(dataDir, opts...)` with functional options (`WithMaxFileSize`,
  `WithMaxKeySize`, `WithMaxValueSize`, `WithSyncOnPut`). Fields are unexported.
  Defaults: 256 MiB file size, 1 KiB key, 1 MiB value, sync on put. The data
  directory has no default and is required.
- Record: fixed 25-byte header (crc, timestamp, sequence number, flags, key size,
  value size), then key, then value. The timestamp is a uint32 kept for audit and
  is not used for ordering. The sequence number is a uint64 owned by the writer,
  restored on open as the highest value seen plus one, and it decides which
  version of a key is newest. Tombstones use a flag byte in the header.
- Concurrency: one writer goroutine owns the active file and the keydir. Writes
  send a request with a reply channel. Reads run on the caller's goroutine
  under `sync.RWMutex`.
- Single writer per directory: an exclusive OS lock (`flock`) on a `LOCK` file.
  Failure to acquire it fails `Open`.
- Startup: a torn record at the tail of the active file is truncated. Corruption
  anywhere else stops the store with an error.
- Files: every data file stays open for the store's lifetime. The file list is a
  `map[string]*dataFile` keyed by file UUID. The active file is a pointer into
  that map. Revisit if the process limit on open files (256 soft limit under
  launchd) becomes a problem.

Open questions are tracked in the conversation, not here.

## Rules for agents

- Do not write code comments unless they are absolutely needed. Names and
  structure should carry the meaning. A comment is justified only for something a
  reader cannot infer from the code, such as a non-obvious invariant or a
  paper-specific detail. Do not add doc comments to every exported symbol, and do
  not narrate what the code does.
- Work in small steps. Build one part at a time and test it before moving on.
- Before writing a new file or changing the design, confirm the decision with the
  user if it isn't already settled above.
- Run `make vet` and `make test` after changes. Run `gofmt -l .` before finishing.
- Do not commit or push unless asked.
- Do not spawn goroutines for reads. Callers already run on their own goroutines.

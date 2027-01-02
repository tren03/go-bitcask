package main

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
)

const headerSize = 25

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: bitcaskdump <file.data>...")
		os.Exit(2)
	}
	for _, path := range os.Args[1:] {
		if err := dump(path); err != nil {
			fmt.Fprintln(os.Stderr, path+":", err)
			os.Exit(1)
		}
	}
}

func dump(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fmt.Printf("== %s (%d bytes)\n", path, len(data))
	fmt.Printf("%8s  %-8s %-12s %-4s %-20s %-20s %s\n", "offset", "seq", "ts", "kind", "key", "value", "crc")
	for off := 0; off < len(data); {
		rest := data[off:]
		if len(rest) < headerSize {
			return fmt.Errorf("offset %d: %d bytes left, header needs %d", off, len(rest), headerSize)
		}
		storedCRC := binary.BigEndian.Uint32(rest[0:4])
		ts := binary.BigEndian.Uint32(rest[4:8])
		seq := binary.BigEndian.Uint64(rest[8:16])
		flags := rest[16]
		keySize := int(binary.BigEndian.Uint32(rest[17:21]))
		valueSize := int(binary.BigEndian.Uint32(rest[21:25]))
		total := headerSize + keySize + valueSize
		if total > len(rest) {
			return fmt.Errorf("offset %d: record needs %d bytes, %d left", off, total, len(rest))
		}
		record := rest[:total]
		crcOK := "ok"
		if crc32.ChecksumIEEE(record[4:]) != storedCRC {
			crcOK = "BAD"
		}
		kind := "put"
		if flags&1 != 0 {
			kind = "del"
		}
		key := record[headerSize : headerSize+keySize]
		value := record[headerSize+keySize:]
		fmt.Printf("%8d  %-8d %-12d %-4s %-20q %-20q %s\n", off, seq, ts, kind, key, value, crcOK)
		off += total
	}
	return nil
}

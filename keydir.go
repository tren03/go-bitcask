package bitcask

type keydirEntry struct {
	fileID    string
	valuePos  int64
	valueSize int
	timestamp uint32
}

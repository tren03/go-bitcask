package bitcask

import (
	"errors"
	"fmt"
	"math"
)

const (
	defaultMaxFileSize  int64 = 256 << 20
	defaultMaxKeySize   int   = 1 << 10
	defaultMaxValueSize int   = 1 << 20
	defaultSyncOnPut    bool  = true
)

const recordHeaderSize = 25

type Config struct {
	dataDir      string
	maxFileSize  int64
	maxKeySize   int
	maxValueSize int
	syncOnPut    bool
}

type Option func(*Config)

func WithMaxFileSize(n int64) Option {
	return func(c *Config) { c.maxFileSize = n }
}

func WithMaxKeySize(n int) Option {
	return func(c *Config) { c.maxKeySize = n }
}

func WithMaxValueSize(n int) Option {
	return func(c *Config) { c.maxValueSize = n }
}

func WithSyncOnPut(on bool) Option {
	return func(c *Config) { c.syncOnPut = on }
}

func New(dataDir string, opts ...Option) (Config, error) {
	c := Config{
		dataDir:      dataDir,
		maxFileSize:  defaultMaxFileSize,
		maxKeySize:   defaultMaxKeySize,
		maxValueSize: defaultMaxValueSize,
		syncOnPut:    defaultSyncOnPut,
	}
	for _, opt := range opts {
		opt(&c)
	}
	if err := c.validate(); err != nil {
		return Config{}, err
	}
	return c, nil
}

func (c Config) validate() error {
	if c.dataDir == "" {
		return errors.New("bitcask: data directory is required")
	}
	if c.maxKeySize <= 0 {
		return fmt.Errorf("bitcask: max key size must be positive, got %d", c.maxKeySize)
	}
	if c.maxKeySize > math.MaxUint32 {
		return fmt.Errorf("bitcask: max key size %d exceeds the 4-byte record field", c.maxKeySize)
	}
	if c.maxValueSize <= 0 {
		return fmt.Errorf("bitcask: max value size must be positive, got %d", c.maxValueSize)
	}
	if c.maxValueSize > math.MaxUint32 {
		return fmt.Errorf("bitcask: max value size %d exceeds the 4-byte record field", c.maxValueSize)
	}
	if c.maxFileSize <= 0 {
		return fmt.Errorf("bitcask: max file size must be positive, got %d", c.maxFileSize)
	}

	maxRecord := int64(recordHeaderSize) + int64(c.maxKeySize) + int64(c.maxValueSize)
	if c.maxFileSize < 2*maxRecord {
		return fmt.Errorf("bitcask: max file size %d is smaller than two maximum records (%d bytes)",
			c.maxFileSize, 2*maxRecord)
	}
	return nil
}

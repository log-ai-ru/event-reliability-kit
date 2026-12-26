package config

import (
	"fmt"
	"io"
	"os"
)

const DefaultMaxSuiteBytes int64 = 1 << 20

type LoadOptions struct {
	MaxBytes int64
}

func LoadFile(path string, options LoadOptions) (any, error) {
	if path == "" {
		return nil, invalid("path", fmt.Errorf("suite path is required"))
	}

	maxBytes := options.MaxBytes
	if maxBytes == 0 {
		maxBytes = DefaultMaxSuiteBytes
	}
	if maxBytes < 1 {
		return nil, invalid("max_bytes", fmt.Errorf("must be positive"))
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, invalid("path", fmt.Errorf("open suite: %w", err))
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, invalid("path", fmt.Errorf("read suite: %w", err))
	}
	if int64(len(data)) > maxBytes {
		return nil, invalid("path", fmt.Errorf("suite exceeds maximum size of %d bytes", maxBytes))
	}
	if len(data) == 0 {
		return nil, invalid("path", fmt.Errorf("suite file is empty"))
	}

	value, err := decodeStrictJSON(data)
	if err != nil {
		return nil, invalid("json", err)
	}

	return value, nil
}

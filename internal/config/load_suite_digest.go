package config

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)

func LoadSuiteFileWithDigest(
	path string,
	options LoadOptions,
) (Suite, string, error) {
	if path == "" {
		return Suite{}, "", invalid("path", fmt.Errorf("suite path is required"))
	}

	maxBytes := options.MaxBytes
	if maxBytes == 0 {
		maxBytes = DefaultMaxSuiteBytes
	}
	if maxBytes < 1 {
		return Suite{}, "", invalid("max_bytes", fmt.Errorf("must be positive"))
	}

	file, err := os.Open(path)
	if err != nil {
		return Suite{}, "", invalid("path", fmt.Errorf("open suite: %w", err))
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return Suite{}, "", invalid("path", fmt.Errorf("read suite: %w", err))
	}
	if int64(len(data)) > maxBytes {
		return Suite{}, "", invalid(
			"path",
			fmt.Errorf("suite exceeds maximum size of %d bytes", maxBytes),
		)
	}
	if len(data) == 0 {
		return Suite{}, "", invalid("path", fmt.Errorf("suite file is empty"))
	}

	value, err := decodeStrictJSON(data)
	if err != nil {
		return Suite{}, "", invalid("json", err)
	}

	suite, err := decodeSuite(value)
	if err != nil {
		return Suite{}, "", err
	}

	digest := fmt.Sprintf("sha256:%x", sha256.Sum256(data))
	return suite, digest, nil
}

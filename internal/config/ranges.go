package config

import (
	"errors"
	"math"
)

func validateDurationNS(value uint64, path string) error {
	if value > math.MaxInt64 {
		return invalid(path, errors.New("duration exceeds supported range"))
	}
	return nil
}

func validatePlatformInt(value uint64, path string) error {
	if value > uint64(math.MaxInt) {
		return invalid(path, errors.New("value exceeds supported integer range"))
	}
	return nil
}

func validateByteLimit(value uint64, path string) error {
	if value >= math.MaxInt64 {
		return invalid(path, errors.New("byte limit exceeds supported range"))
	}
	return nil
}

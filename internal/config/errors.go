package config

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidSuite       = errors.New("invalid suite")
	ErrUnsupportedVersion = errors.New("unsupported suite version")
	ErrDuplicateKey       = errors.New("duplicate JSON object key")
)

type ValidationError struct {
	Path string
	Err  error
}

func (e *ValidationError) Error() string {
	if e.Path == "" {
		return fmt.Sprintf("%v: %v", ErrInvalidSuite, e.Err)
	}
	return fmt.Sprintf("%v at %s: %v", ErrInvalidSuite, e.Path, e.Err)
}

func (e *ValidationError) Unwrap() error {
	return e.Err
}

func invalid(path string, err error) error {
	if err == nil {
		return nil
	}
	return &ValidationError{Path: path, Err: err}
}

package main

import (
	"errors"
	"fmt"
	"strconv"
)

type runFlags struct {
	suitePath       string
	outputDir       string
	format          string
	seed            uint64
	seedSet         bool
	allowExternal   bool
	confirmExternal bool
}

func parseRunFlags(args []string) (runFlags, error) {
	flags := runFlags{
		outputDir: "./erk-results",
		format:    "json,markdown",
	}

	seen := make(map[string]bool)

	for i := 0; i < len(args); i++ {
		name := args[i]

		switch name {
		case "--suite", "--output-dir", "--format", "--seed":
			if seen[name] {
				return runFlags{}, fmt.Errorf("duplicate flag %s", name)
			}
			seen[name] = true

			if i+1 >= len(args) || args[i+1] == "" {
				return runFlags{}, fmt.Errorf("flag %s requires a value", name)
			}
			i++

			switch name {
			case "--suite":
				flags.suitePath = args[i]
			case "--output-dir":
				flags.outputDir = args[i]
			case "--format":
				flags.format = args[i]
			case "--seed":
				value, err := strconv.ParseUint(args[i], 10, 64)
				if err != nil {
					return runFlags{}, errors.New("--seed must be an unsigned 64-bit integer")
				}
				flags.seed = value
				flags.seedSet = true
			}

		case "--allow-external", "--confirm-external":
			if seen[name] {
				return runFlags{}, fmt.Errorf("duplicate flag %s", name)
			}
			seen[name] = true

			if name == "--allow-external" {
				flags.allowExternal = true
			} else {
				flags.confirmExternal = true
			}

		default:
			return runFlags{}, fmt.Errorf("unknown run argument %q", name)
		}
	}

	if flags.suitePath == "" {
		return runFlags{}, errors.New("--suite is required")
	}

	if flags.outputDir == "" {
		return runFlags{}, errors.New("--output-dir must not be empty")
	}

	if flags.format != "json" &&
		flags.format != "markdown" &&
		flags.format != "json,markdown" {
		return runFlags{}, errors.New("--format must be json, markdown, or json,markdown")
	}

	if flags.confirmExternal && !flags.allowExternal {
		return runFlags{}, errors.New("--confirm-external requires --allow-external")
	}

	return flags, nil
}

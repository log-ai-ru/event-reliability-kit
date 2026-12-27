package main

import (
	"fmt"
	"os"

	"github.com/log-ai-ru/event-reliability-kit/internal/config"
	"github.com/log-ai-ru/event-reliability-kit/internal/version"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: erk <validate|run|list|describe|version>")
		return 4
	}

	switch args[0] {
	case "validate":
		return runValidate(args[1:])
	case "run":
		return runCommand(args[1:])
	case "list":
		return runList(args[1:])
	case "describe":
		return runDescribe(args[1:])
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(os.Stderr, "usage: erk version")
			return 4
		}
		fmt.Printf("erk %s\n", version.Binary)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		return 4
	}
}

func runValidate(args []string) int {
	if len(args) != 2 || args[0] != "--suite" || args[1] == "" {
		fmt.Fprintln(os.Stderr, "usage: erk validate --suite PATH")
		return 4
	}

	_, err := config.LoadSuiteFile(args[1], config.LoadOptions{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid suite: %v\n", err)
		return 3
	}

	fmt.Println("suite is valid")
	return 0
}

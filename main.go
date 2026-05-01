package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if err := run(); err != nil {
		if _, isExecErr := errors.AsType[*exec.ExitError](err); !isExecErr {
			fmt.Fprintf(os.Stderr, "%s\n", err)
		}
		os.Exit(1)
	}
}

func run() error {
	args := os.Args[1:]

	if len(args) == 0 {
		return fmt.Errorf("gomodtool: argument required")
	}

	switch args[0] {
	case "get":
		return getCmd(args[1:]...)
	default:
		return toolCmd(args...)
	}
}

func getCmd(args ...string) error {
	switch {
	case len(args) == 0:
		return fmt.Errorf(`gomodtool: missing "gomodtool get" argument`)
	case len(args) > 1:
		return fmt.Errorf(`gomodtool: "gomodtool get" accepts a single argument`)
	}

	r, err := newRunnerFromPackage(args[0])
	if err != nil {
		return err
	}
	return r.get()
}

func toolCmd(args ...string) error {
	r, err := newRunnerFromBinaryName(args[0])
	if err != nil {
		return err
	}
	return r.tool(args[1:]...)
}

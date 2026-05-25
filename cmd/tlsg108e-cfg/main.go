package main

import (
	"fmt"
	"io"
	"os"

	"tlsg108e-cfg/internal/cfg"
	"tlsg108e-cfg/internal/yamlout"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "tlsg108e-cfg:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: tlsg108e-cfg <path|->")
	}

	var raw []byte
	var err error
	if args[0] == "-" {
		raw, err = io.ReadAll(stdin)
	} else {
		raw, err = os.ReadFile(args[0])
	}
	if err != nil {
		return fmt.Errorf("reading input: %w", err)
	}

	config, err := cfg.Decode(raw)
	if err != nil {
		return err
	}

	_, err = io.WriteString(stdout, yamlout.Emit(config))
	return err
}

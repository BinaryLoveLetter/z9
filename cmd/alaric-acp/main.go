package main

import (
	"fmt"
	"io"
	"os"

	"github.com/alaric-ai/alaric/internal/acp"
)

const version = "local"

func main() {
	if err := run(os.Stdin, os.Stdout, os.Stderr); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "alaric-acp: %v\n", err)
		os.Exit(1)
	}
}

func run(stdin io.Reader, stdout io.Writer, stderr io.Writer) error {
	_ = stderr
	return acp.NewServer(version).Serve(stdin, stdout)
}

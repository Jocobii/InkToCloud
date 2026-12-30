// Command inktocloud backs up reMarkable documents.
//
// This is a proof of concept. It can export one document and does nothing else.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

// Exit codes. docs/SPECIFICATION.md describes them.
const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
)

const usage = `InkToCloud backs up reMarkable documents. Proof of concept: do not rely on it.

Usage:
  inktocloud export --name "Document" > document.rmdoc

Commands:
  export    Write one document to standard output as an .rmdoc archive
`

// errUsage marks mistakes in how the command was called.
var errUsage = errors.New("invalid use")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	err := dispatch(ctx, args, stdout, stderr)
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return exitOK
	case errors.Is(err, errUsage):
		fmt.Fprintf(stderr, "Error: %v\n\n%s", err, usage)
		return exitUsage
	default:
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return exitFailed
	}
}

func dispatch(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("%w: missing command", errUsage)
	}
	switch command, rest := args[0], args[1:]; command {
	case "export":
		logger := slog.New(slog.NewTextHandler(stderr, nil))
		return export(ctx, rest, stdout, stderr, logger)
	case "help", "-h", "--help":
		_, err := io.WriteString(stdout, usage)
		return err
	default:
		return fmt.Errorf("%w: unknown command %q", errUsage, command)
	}
}

// Command inktocloud backs up reMarkable documents.
//
// It is in development and has no automatic backup yet.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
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

const usage = `InkToCloud backs up reMarkable documents. In development: do not rely on it.

Usage:
  inktocloud connect
  inktocloud run --only "Document"
  inktocloud export --name "Document" > document.rmdoc

Commands:
  connect   Connect this tablet to the receiver in your Google account
  run       Back up one document to your Drive
  export    Write one document to standard output as an .rmdoc archive
`

// errUsage marks mistakes in how the command was called.
var errUsage = errors.New("invalid use")

// console holds the streams a command reads from and writes to.
type console struct {
	in  io.Reader
	out io.Writer
	err io.Writer
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	os.Exit(run(ctx, os.Args[1:], console{in: os.Stdin, out: os.Stdout, err: os.Stderr}))
}

func run(ctx context.Context, args []string, c console) int {
	err := dispatch(ctx, args, c)
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return exitOK
	case errors.Is(err, errUsage):
		fmt.Fprintf(c.err, "Error: %v\n\n%s", err, usage)
		return exitUsage
	default:
		fmt.Fprintf(c.err, "Error: %v\n", err)
		return exitFailed
	}
}

func dispatch(ctx context.Context, args []string, c console) error {
	if len(args) == 0 {
		return fmt.Errorf("%w: missing command", errUsage)
	}
	switch command, rest := args[0], args[1:]; command {
	case "connect":
		return connect(ctx, rest, c)
	case "run":
		return backUp(ctx, rest, c)
	case "export":
		return export(ctx, rest, c)
	case "help", "-h", "--help":
		_, err := io.WriteString(c.out, usage)
		return err
	default:
		return fmt.Errorf("%w: unknown command %q", errUsage, command)
	}
}

// parseFlags parses args and marks mistakes as errUsage.
func parseFlags(flags *flag.FlagSet, args []string, c console) error {
	flags.SetOutput(c.err)
	err := flags.Parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return err
	case err != nil:
		return fmt.Errorf("%w: %w", errUsage, err)
	case flags.NArg() > 0:
		return fmt.Errorf("%w: unexpected argument %q", errUsage, flags.Arg(0))
	}
	return nil
}

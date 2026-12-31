// Command inktocloud backs up reMarkable documents.
//
// It is in development. docs/technical describes the design.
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

// Exit codes. docs/technical/architecture.md describes them.
const (
	exitOK         = 0
	exitFailed     = 1
	exitUsage      = 2
	exitConditions = 3
)

// version is set when a release is built.
var version = "development"

const usage = `InkToCloud backs up reMarkable documents. In development: do not rely on it.

Usage:
  inktocloud <command> [options]

Commands:
  connect                     Connect this tablet to the receiver in your Google account
  run                         Back up everything that changed
  run --only "Document"       Back up one document
  run --confirm-missing       Also set aside the backups of many deleted documents
  schedule --until-restart    Back up automatically until the tablet restarts
  unschedule                  Stop automatic backups
  status                      Show the last backup and whether automatic backups are on
  disconnect                  Stop automatic backups and forget the receiver
  export --name "Document"    Write one document to standard output as an .rmdoc archive
  measurements                Compare battery use with and without backups
  version                     Show the version of this program
`

// errConditions means that this is not a good moment for an automatic backup.
var errConditions = errors.New("backup skipped")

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
	case errors.Is(err, errConditions):
		fmt.Fprintln(c.err, err)
		return exitConditions
	default:
		fmt.Fprintf(c.err, "Error: %v\n", err)
		return exitFailed
	}
}

func dispatch(ctx context.Context, args []string, c console) error {
	if len(args) == 0 {
		return fmt.Errorf("%w: missing command", errUsage)
	}
	commands := map[string]func(context.Context, []string, console) error{
		"check":        check,
		"connect":      connect,
		"disconnect":   disconnect,
		"export":       export,
		"measure":      takeMeasurement,
		"measurements": showMeasurements,
		"run":          backUp,
		"schedule":     startSchedule,
		"status":       status,
		"unschedule":   stopSchedule,
	}
	name := args[0]
	if name == "help" || name == "-h" || name == "--help" {
		_, err := io.WriteString(c.out, usage)
		return err
	}
	if name == "version" || name == "--version" {
		_, err := fmt.Fprintln(c.out, version)
		return err
	}
	command, found := commands[name]
	if !found {
		return fmt.Errorf("%w: unknown command %q", errUsage, name)
	}
	return command(ctx, args[1:], c)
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

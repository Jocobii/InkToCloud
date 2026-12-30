package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Jocobii/InkToCloud/internal/device"
	"github.com/Jocobii/InkToCloud/internal/xochitl"
)

// export writes the document called --name to standard output and a summary to
// standard error.
func export(ctx context.Context, args []string, c console) (err error) {
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	name := flags.String("name", "", "exact name of the document")
	source := flags.String("source", xochitl.DefaultDir, "folder with the notes app's documents")
	if err := parseFlags(flags, args, c); err != nil {
		return err
	}
	if *name == "" {
		return fmt.Errorf("%w: --name is required", errUsage)
	}
	if isTerminal(c.out) {
		return fmt.Errorf("%w: send the output to a file, for example with > document.rmdoc", errUsage)
	}

	library, closer, err := openLibrary(*source, c)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closer.Close()) }()

	doc, err := findByName(ctx, library, *name)
	if err != nil {
		return err
	}

	digest := sha256.New()
	counter := &countingWriter{w: io.MultiWriter(c.out, digest)}
	if err := library.Package(ctx, doc, counter); err != nil {
		return err
	}

	fmt.Fprintf(c.err, "Exported %d bytes\nSHA-256: %x\n", counter.n, digest.Sum(nil))
	fmt.Fprintf(c.err, "Peak memory: %s\n", formatBytes(int64(device.PeakMemory())))
	return nil
}

// countingWriter counts the bytes written to w.
type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

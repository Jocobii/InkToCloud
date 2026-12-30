package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/Jocobii/InkToCloud/internal/backup"
	"github.com/Jocobii/InkToCloud/internal/xochitl"
)

// export writes the document called --name to stdout and a summary to stderr.
func export(ctx context.Context, args []string, stdout, stderr io.Writer, logger *slog.Logger) (err error) {
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	flags.SetOutput(stderr)
	name := flags.String("name", "", "exact name of the document")
	source := flags.String("source", xochitl.DefaultDir, "folder with the notes app's documents")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if *name == "" {
		return fmt.Errorf("%w: --name is required", errUsage)
	}
	if isTerminal(stdout) {
		return fmt.Errorf("%w: send the output to a file, for example with > document.rmdoc", errUsage)
	}

	// A Root cannot be used to reach files outside its folder.
	root, err := os.OpenRoot(*source)
	if err != nil {
		return fmt.Errorf("open notes folder: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()

	library := xochitl.NewLibrary(root.FS(), logger)
	docs, err := library.List(ctx)
	if err != nil {
		return err
	}
	doc, err := findByName(docs, *name)
	if err != nil {
		return err
	}

	digest := sha256.New()
	counter := &countingWriter{w: io.MultiWriter(stdout, digest)}
	if err := library.Package(ctx, doc, counter); err != nil {
		return err
	}

	fmt.Fprintf(stderr, "Exported %d bytes\nSHA-256: %x\n", counter.n, digest.Sum(nil))
	if peak := peakMemory(); peak != "" {
		fmt.Fprintf(stderr, "Peak memory: %s\n", peak)
	}
	return nil
}

// findByName returns the only document with the given name.
func findByName(docs []backup.Document, name string) (backup.Document, error) {
	var matches []backup.Document
	for _, doc := range docs {
		if doc.Name == name {
			matches = append(matches, doc)
		}
	}
	switch len(matches) {
	case 0:
		return backup.Document{}, fmt.Errorf("no document is called %q; check capital letters and accents", name)
	case 1:
		return matches[0], nil
	default:
		return backup.Document{}, fmt.Errorf("%d documents are called %q; rename one and try again", len(matches), name)
	}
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

// peakMemory returns the most physical memory this process has used, as Linux
// reports it. It returns "" where that information is not available.
func peakMemory() string {
	f, err := os.Open("/proc/self/status")
	if err != nil {
		return ""
	}
	defer f.Close()

	lines := bufio.NewScanner(f)
	for lines.Scan() {
		if value, ok := strings.CutPrefix(lines.Text(), "VmHWM:"); ok {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

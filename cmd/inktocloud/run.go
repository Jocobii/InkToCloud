package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/Jocobii/InkToCloud/internal/backup"
	"github.com/Jocobii/InkToCloud/internal/config"
	"github.com/Jocobii/InkToCloud/internal/receiver"
	"github.com/Jocobii/InkToCloud/internal/xochitl"
)

// defaultTempDir is on the tablet's storage. /tmp may be kept in memory.
const defaultTempDir = "/home/root/.local/share/inktocloud/tmp"

// backUp sends the document called --only to the receiver.
func backUp(ctx context.Context, args []string, c console) (err error) {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	only := flags.String("only", "", "exact name of the document to back up")
	path := flags.String("config", config.DefaultPath, "configuration file")
	source := flags.String("source", xochitl.DefaultDir, "folder with the notes app's documents")
	tempDir := flags.String("temp", defaultTempDir, "folder for unfinished archives")
	if err := parseFlags(flags, args, c); err != nil {
		return err
	}
	if *only == "" {
		return fmt.Errorf("%w: --only is required; backing up everything is not available yet", errUsage)
	}

	settings, err := config.Load(*path)
	if errors.Is(err, fs.ErrNotExist) {
		return errors.New("this tablet is not connected; run inktocloud connect")
	}
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*tempDir, 0o700); err != nil {
		return fmt.Errorf("create temporary folder: %w", err)
	}

	library, closer, err := openLibrary(*source, c)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closer.Close()) }()

	doc, err := findByName(ctx, library, *only)
	if err != nil {
		return err
	}

	client := receiver.NewClient(settings.ReceiverURL, settings.Key, receiver.NewHTTPClient())
	start := time.Now()
	size, err := backup.NewRunner(library, client, *tempDir).BackUp(ctx, doc)
	if err != nil {
		return err
	}

	fmt.Fprintf(c.err, "Backed up %d bytes in %.1f s\n", size, time.Since(start).Seconds())
	printPeakMemory(c)
	return nil
}

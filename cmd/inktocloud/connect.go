package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/Jocobii/InkToCloud/internal/config"
	"github.com/Jocobii/InkToCloud/internal/receiver"
)

// connect pairs the tablet with a receiver and saves the connection. It asks for
// the address, so that it does not end up in the command history.
func connect(ctx context.Context, args []string, c console) error {
	flags := flag.NewFlagSet("connect", flag.ContinueOnError)
	path := flags.String("config", config.DefaultPath, "configuration file")
	if err := parseFlags(flags, args, c); err != nil {
		return err
	}

	fmt.Fprint(c.err, "Web app URL: ")
	line, err := bufio.NewReader(c.in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("read the URL: %w", err)
	}
	address := strings.TrimSpace(line)
	if err := receiver.CheckURL(address); err != nil {
		return err
	}

	key := newKey()
	if err := receiver.NewClient(address, key, receiver.NewHTTPClient()).Pair(ctx); err != nil {
		return err
	}
	if err := config.Save(*path, config.Config{ReceiverURL: address, Key: key}); err != nil {
		return fmt.Errorf("%w; run setup in Apps Script and connect again", err)
	}

	fmt.Fprintln(c.err, "Connected. This tablet can now send backups to your Drive.")
	return nil
}

// newKey returns 256 random bits as hexadecimal text.
func newKey() string {
	key := make([]byte, 32)
	rand.Read(key) // Never returns an error: it stops the program instead.
	return hex.EncodeToString(key)
}

// Package config stores how to reach the receiver, including the secret key.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// DefaultPath is where the tablet keeps the configuration.
const DefaultPath = "/home/root/.config/inktocloud/config.json"

// ErrExposed means other users of the device can read the configuration.
var ErrExposed = errors.New("configuration can be read by other users")

// Config holds the connection with the receiver.
type Config struct {
	ReceiverURL string `json:"receiverUrl"`
	Key         string `json:"key"`
}

// Load reads the configuration at path.
func Load(path string) (Config, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Config{}, fmt.Errorf("read configuration: %w", err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return Config{}, fmt.Errorf("read configuration: %w", ErrExposed)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read configuration: %w", err)
	}

	var c Config
	// The cause is left out because it could quote the key.
	if json.Unmarshal(data, &c) != nil || c.ReceiverURL == "" || c.Key == "" {
		return Config{}, errors.New("read configuration: the file is damaged; connect again")
	}
	return c, nil
}

// Save replaces the configuration at path. Only the owner can read it.
//
// The file is swapped in one step, so a power loss cannot leave it half written.
func Save(path string, c Config) (err error) {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("save configuration: %w", err)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("save configuration: %w", err)
	}
	// CreateTemp makes files that only the owner can read.
	temp, err := os.CreateTemp(dir, ".config-*")
	if err != nil {
		return fmt.Errorf("save configuration: %w", err)
	}
	defer func() {
		if err != nil {
			err = fmt.Errorf("save configuration: %w", errors.Join(err, os.Remove(temp.Name())))
		}
	}()

	_, writeErr := temp.Write(append(data, '\n'))
	if err := errors.Join(writeErr, temp.Sync(), temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}

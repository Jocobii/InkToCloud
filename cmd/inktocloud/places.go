package main

import (
	"flag"
	"path/filepath"

	"github.com/Jocobii/InkToCloud/internal/config"
	"github.com/Jocobii/InkToCloud/internal/xochitl"
)

// defaultDataDir is on the tablet's storage. /tmp may be kept in memory.
const defaultDataDir = "/home/root/.local/share/inktocloud"

// places are the files and folders the program uses.
type places struct {
	config string
	source string
	data   string
}

// addPlaces adds options to change the places, which tests need.
func addPlaces(flags *flag.FlagSet) *places {
	var p places
	flags.StringVar(&p.config, "config", config.DefaultPath, "configuration file")
	flags.StringVar(&p.source, "source", xochitl.DefaultDir, "folder with the notes app's documents")
	flags.StringVar(&p.data, "data", defaultDataDir, "folder for the program's own files")
	return &p
}

func (p *places) state() string        { return filepath.Join(p.data, "state.json") }
func (p *places) temp() string         { return filepath.Join(p.data, "tmp") }
func (p *places) lock() string         { return filepath.Join(p.data, "lock") }
func (p *places) measurements() string { return filepath.Join(p.data, "measurements.csv") }

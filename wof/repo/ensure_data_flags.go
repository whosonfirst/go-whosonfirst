package repo

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
)

// ensure_data_filename is the value of the -filename flag.
var ensure_data_filename string

// ensure_data_remove_placeholder is the value of the -remove-placeholder flag.
var ensure_data_remove_placeholder bool

// ensure_data_dry_run is the value of the -dry-run flag.
var ensure_data_dry_run bool

// ensure_data_verbose is the value of the -verbose flag.
var ensure_data_verbose bool

// newEnsureDataFlagSet returns the flag.FlagSet for the "repo ensure-data" command.
func newEnsureDataFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("repo ensure-data")

	fs.StringVar(&ensure_data_filename, "filename", ".gitkeep", "The placeholder filename to create when the data directory is empty.")
	fs.BoolVar(&ensure_data_remove_placeholder, "remove-placeholder", false, "Remove the placeholder file if the data directory already contains other entries.")
	fs.BoolVar(&ensure_data_dry_run, "dry-run", false, "Report what would be changed without modifying the filesystem.")
	fs.BoolVar(&ensure_data_verbose, "verbose", false, "Enable verbose (debug) logging.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Ensure each repository contains a data/ directory, adding a placeholder file when empty so Git tracks it.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s repo ensure-data [options] [repo-path(N)...]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}

package export

import (
	"flag"

	"github.com/sfomuseum/go-flags/flagset"
)

// exporter_uri is the value of the -exporter-uri flag, used to create the export.Exporter.
var exporter_uri string

// DefaultFlagSet returns a new flag set defining the flags used by the export application.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("export")

	fs.StringVar(&exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst-export/v3.Exporter URI")

	return fs
}

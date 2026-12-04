package uri

import (
	"context"
	"fmt"
	_ "log/slog"
	"path/filepath"

	wof_uri "github.com/whosonfirst/go-whosonfirst/v4/uri"
	"github.com/whosonfirst/go-whosonfirst/v4/wof"
	"github.com/whosonfirst/go-whosonfirst/v4/wof/uris"
)

// URICommand is the wof.Command that prints the relative (nested) path for Who's On First IDs.
type URICommand struct {
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "uri", NewURICommand)
}

// NewURICommand returns a new URICommand; 'cmd' is ignored.
func NewURICommand(ctx context.Context, cmd string) (wof.Command, error) {

	c := &URICommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and prints the relative path (optionally joined to a prefix) for each ID or URI named by the remaining arguments.
func (c *URICommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()
	fs.Parse(args)

	fs_uris := fs.Args()

	cb := func(ctx context.Context, cb_uri string) error {

		id, uri_args, err := wof_uri.ParseURI(cb_uri)

		if err != nil {
			return err
		}

		rel_path, err := wof_uri.Id2RelPath(id, uri_args)

		if err != nil {
			return err
		}

		if prefix != "" {
			rel_path = filepath.Join(prefix, rel_path)
		}

		fmt.Println(rel_path)
		return nil
	}

	return uris.ExpandURIsWithCallback(ctx, cb, fs_uris...)
}

package edit

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	_ "github.com/whosonfirst/go-reader-github/v2"
	_ "github.com/whosonfirst/go-whosonfirst/v5/findingaid/reader"

	"github.com/aaronland/go-http/v5/maps"
	"github.com/aaronland/gocloud/runtimevar"
	"github.com/sfomuseum/go-www-show/v2"
	go_reader "github.com/whosonfirst/go-reader/v2"
	wof_uri "github.com/whosonfirst/go-whosonfirst/v5/uri"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/edit/http/api"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/edit/http/www"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/edit/static"
	edit_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/uris"
	edit_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	gh_writer "github.com/whosonfirst/go-writer-github/v3"
)

// WOF_FINDINGAID_READER_URI is a special -reader-uri value that is replaced with a reader for data.whosonfirst.org using the finding aid.
const WOF_FINDINGAID_READER_URI string = "wof-findingaid://"

// WOF_PR_WRITER_URI is a special -writer-uri value that is replaced with a GitHub API pull request writer for the whosonfirst-data organization.
const WOF_PR_WRITER_URI string = "wof-pr://"

// RunOptions defines options for RunWithOptions.
type RunOptions struct {
	// URIs are the records to edit.
	URIs []string
	// Verbose enables debug logging.
	Verbose bool
}

// EditCommand is the wof.Command that serves a local web application for editing records.
type EditCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by EditCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "edit", NewEditCommand)
}

// NewEditCommand returns a new EditCommand; 'cmd' is ignored.
func NewEditCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &EditCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and then calls RunWithOptions with the remaining arguments as URIs.
func (c *EditCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()
	fs.Parse(args)

	uris := fs.Args()

	opts := &RunOptions{
		URIs:    uris,
		Verbose: verbose,
	}

	return RunWithOptions(ctx, opts)
}

// RunWithOptions copies the records in 'opts.URIs' to a temporary directory and serves a local web application, opened
// in a browser, for editing them. Saved edits are written to the configured writer and the temporary directory is removed on return.
// Settings other than those in 'opts' (reader, writer, map and so on) are taken from the package-level flag variables.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	if opts.Verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	logger := slog.Default()

	// START OF canned "WOF" readers and writers

	if reader_uri == WOF_FINDINGAID_READER_URI {

		logger.Debug("Automatically configuring data.whosonfirst.org reader URI")

		reader_uri = "findingaid://https/data.whosonfirst.org/findingaid?template=https://raw.githubusercontent.com/whosonfirst-data/{repo}/master/data/"
		ensure_rel_path = true
	}

	if writer_uri == WOF_PR_WRITER_URI {

		logger.Debug("Automatically configuring whosonfirst-data Github API PR writer URI")

		if access_token_uri == "" {
			return fmt.Errorf("-gh-access-token-uri may not be empty if -writer-uri flag is '%s'", WOF_PR_WRITER_URI)
		}

		pr_access_token, err := runtimevar.StringVar(ctx, access_token_uri)

		if err != nil {
			return fmt.Errorf("Failed to derive access token for use with %s writer, %w", WOF_PR_WRITER_URI, err)
		}

		pr_access_token = strings.TrimSpace(pr_access_token)

		// Remember: Anything with "{...}" strings gets rewritten on the fly in http/api/save.go

		wr_q := url.Values{}
		wr_q.Set("access_token", pr_access_token)
		wr_q.Set("prefix", "data")
		wr_q.Set("pr-branch", "wof-cli-edit-{UUID}")
		wr_q.Set("pr-title", "Update {PLACETYPE} {NAME}")
		wr_q.Set("pr-description", "Updating {URI} using wof-cli edit")
		wr_q.Set("pr-ensure-repo", "true")

		wr_u := url.URL{}
		wr_u.Scheme = gh_writer.GITHUBAPI_PR_SCHEME
		wr_u.Host = "whosonfirst-data"
		wr_u.Path = "{REPO}"
		wr_u.RawQuery = wr_q.Encode()

		writer_uri = wr_u.String()
		ensure_rel_path = true
	}

	// END OF canned "WOF" readers and writers

	if reader_uri != "" {

		if writer_uri == "" {
			return fmt.Errorf("-writer-uri must be specified if -reader-uri is not-empty")
		}
	}

	if writer_uri != "" {

		if reader_uri == "" {
			return fmt.Errorf("-reader-uri must be specified if -writer-uri is not-empty")
		}
	}

	if writer_uri == "" {
		writer_uri = fmt.Sprintf("%s://", edit_writer.WRITER_SCHEME)
	}

	if reader_uri == "" {
		reader_uri = fmt.Sprintf("%s://", edit_reader.READER_SCHEME)
	}

	rdr, err := go_reader.NewReader(ctx, reader_uri)

	if err != nil {
		return fmt.Errorf("Failed to create reader, %w", err)
	}

	// Remember: The whosonfirst/go-writer instance is created at runtime by the http/api/save handler.

	// START OF copy all the records to a temporary directory which
	// will then be used to serve an os.Root instance from the web server
	tmpdir, err := os.MkdirTemp("", "wof-edit")

	if err != nil {
		return fmt.Errorf("Failed to create temp dir, %w", err)
	}

	logger = logger.With("tmpdir", tmpdir)
	logger.Debug("Tmpdir created")

	defer func() {
		logger.Debug("Remove tmpdir")
		err := os.RemoveAll(tmpdir)

		if err != nil {
			logger.Error("Failed to remove tmpdir on program exit", "error", err)
		}
	}()

	root, err := os.OpenRoot(tmpdir)

	if err != nil {
		return fmt.Errorf("Failed to open root, %w", err)
	}

	// START OF can we update all the tools in wof-cli to use this
	// (wrapped in a function or something)

	uri_map := new(sync.Map)

	cb := func(ctx context.Context, uri string) error {

		logger := slog.Default()
		logger = logger.With("uri", uri)
		logger.Debug("Process record")

		id, uri_args, err := wof_uri.ParseURI(uri)

		if err != nil {
			return fmt.Errorf("Failed to parse '%s', %w", uri, err)
		}

		fname, err := wof_uri.Id2Fname(id, uri_args)

		if err != nil {
			return fmt.Errorf("Failed to create fname from URI, %w", err)
		}

		if ensure_rel_path {

			rel_path, err := wof_uri.Id2RelPath(id, uri_args)

			if err != nil {
				return fmt.Errorf("Failed to derive relative path for %s, %w", uri, err)
			}

			uri = rel_path
		}

		logger.Debug("Read URI", "uri", uri)
		uri_r, err := rdr.Read(ctx, uri)

		if err != nil {
			return err
		}

		defer uri_r.Close()

		err = copyToRoot(root, uri_map, fname, uri, uri_r)

		if err != nil {
			return err
		}

		logger.Debug("Copy record to tmpdir root", "uri", uri, "fname", fname)
		return nil
	}

	err = uris.ExpandURIsWithCallback(ctx, cb, opts.URIs...)

	if err != nil {
		return fmt.Errorf("Failed to run, %w", err)
	}

	// END OF can we update all the tools in wof-cli to use this
	// (modulo the copying files around part...

	// END OF copy all the records to a temporary directory

	// See this? This is not the way the rest of the wof-cli package works (at least
	// not yet) but we're doing it this way so that the http/mux code (below) can be
	// used by other projects and can just expect to write changes to a generic Writer
	// implementation.

	// START OF make this a function... maybe?
	// Remember (because I've forgotten at least once already) that "root" and
	// "uri_map" are local clones of the data being edited, independent of its
	// source, and "wtr" is the tool we use to write that data to a target which may
	// or may not be the same as the source.

	mux := http.NewServeMux()

	map_opts := &maps.AssignMapConfigHandlerOptions{
		MapProvider:          map_provider,
		MapTileURI:           map_tile_uri,
		ProtomapsTheme:       protomaps_theme,
		ProtomapsMaxDataZoom: protomaps_max_data_zoom,
	}

	err = maps.AssignMapConfigHandler(map_opts, mux, "/map.json")

	if err != nil {
		return fmt.Errorf("Failed to assign map config handler, %w", err)
	}

	list_handler := api.ListHandler(root)
	mux.Handle("/api/list", list_handler)

	save_handler := api.SaveHandler(root, uri_map, writer_uri)
	mux.Handle("/api/save/", save_handler)

	data_handler := www.DataHandler(root)
	data_handler = http.StripPrefix("/data/", data_handler)
	mux.Handle("/data/", data_handler)

	// The actual web application (HTML + CSS + JavaScript)

	static_handler := www.StaticHandler(static.FS)
	mux.Handle("/", static_handler)

	// END OF make this a function... maybe?

	browser, err := show.NewBrowser(ctx, "web://")

	if err != nil {
		return err
	}

	show_opts := &show.RunOptions{
		Browser: browser,
		Mux:     mux,
		// This must be non-zero or go-www-show v2.1.0 panics.
		EnsureServiceDelay: 100 * time.Millisecond,
	}

	return show.RunWithOptions(ctx, show_opts)
}

// copyToRoot copies the body of the record read from r in to fname in root and records its source URI in uri_map.
// It is an error for two different source URIs to map to the same filename.
func copyToRoot(root *os.Root, uri_map *sync.Map, fname string, uri string, r io.Reader) error {

	v, exists := uri_map.LoadOrStore(fname, uri)

	if exists && v.(string) != uri {
		return fmt.Errorf("Unable to edit %s and %s at the same time because both are named %s", v.(string), uri, fname)
	}

	wr, err := root.OpenFile(fname, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)

	if err != nil {
		return fmt.Errorf("Failed to open %s in root, %w", fname, err)
	}

	_, err = io.Copy(wr, r)

	if err != nil {
		wr.Close()
		return fmt.Errorf("Failed to copy %s to root, %w", uri, err)
	}

	err = wr.Close()

	if err != nil {
		return fmt.Errorf("Failed to close %s after writing, %w", uri, err)
	}

	return nil
}

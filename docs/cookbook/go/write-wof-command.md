# Write a new `wof` command

This recipe walks through how to add a new grouped subcommand to `wof` using [`wof repo re-export`](../../../wof/repo/README.md) as a complete, real example.

The command lives in two places:

1. `wof/repo/` — the command implementation, flags, tests, and README.
2. `app/wof/repo.go` — a small build-tag-guarded import that registers the command with the `wof` binary.

```text
wof/repo/
  doc.go
  command.go
  re_export_flags.go
  re_export.go
  re_export_test.go
  README.md
app/wof/
  repo.go
```

---

## 1. Register the command (`wof/repo/command.go`)

`wof` dispatches commands through a registry defined in `wof/command.go`. A grouped command like `wof repo` registers `"repo"` once in `init()`, keeps a map of subcommand names to handler functions, and forwards the remaining arguments.

```go
package repo

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

var commands = map[string]func(context.Context, []string) error{
	"re-export": runReExport,
}

type RepoCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "repo", NewRepoCommand)
}

func NewRepoCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &RepoCommand{}
	return c, nil
}
```

* `commands` maps the subcommand string typed on the CLI (`re-export`) to the function that runs it (`runReExport`). Adding another subcommand later (for example `wof repo check`) only requires adding one entry here and its own files.
* `init()` registers `NewRepoCommand` under the `"repo"` scheme. Because `wof.NewCommand` looks up schemes in the registry, the package must be imported somewhere (see step 5).
* `NewRepoCommand` satisfies `wof.CommandInitializationFunc`. The `cmd` argument is ignored because this factory only constructs `RepoCommand`.

Next, `Run` implements `wof.Command`:

```go
func (c *RepoCommand) Run(ctx context.Context, args []string) error {

	names := strings.Join(slices.Sorted(maps.Keys(commands)), ", ")
	usage := fmt.Sprintf("Usage: wof repo [CMD] [OPTIONS]\nValid commands are: %s", names)

	if len(args) == 0 {
		return fmt.Errorf("Missing repo command\n%s", usage)
	}

	if args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}

	run, exists := commands[args[0]]

	if !exists {
		return fmt.Errorf("Invalid repo command '%s'\n%s", args[0], usage)
	}

	err := run(ctx, args[1:])

	if err == flag.ErrHelp {
		return nil
	}

	return err
}
```

* `args` contains everything after `wof repo` (so for `wof repo re-export -writer-uri stdout:// ...`, `args[0]` is `"re-export"` and `args[1:]` are the subcommand's flags and positional arguments).
* If the user asks for help on the subcommand (`wof repo re-export -h`), `fs.Parse` returns `flag.ErrHelp`. Treating it as `nil` lets the usage text print cleanly without a failure exit message.

---

## 2. Define the flags (`wof/repo/re_export_flags.go`)

Each subcommand builds its own `*flag.FlagSet` using `github.com/sfomuseum/go-flags/flagset`. Package-level variables are prefixed with the subcommand name (`re_export_...`) so future subcommands in `wof/repo` won't collide.

```go
var re_export_iterator_uri string
var re_export_exporter_uri string
var re_export_writer_uri string
var re_export_skip_alt bool
var re_export_only_if_changed bool
var re_export_verbose bool

var re_export_access_token_uri string
var re_export_pr_owner string
var re_export_gh_fork bool

func newReExportFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("repo re-export")

	fs.StringVar(&re_export_iterator_uri, "iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI.")
	fs.StringVar(&re_export_exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI.")
	fs.StringVar(&re_export_writer_uri, "writer-uri", "null://", "A valid whosonfirst/go-writer/v3.Writer URI. \"wof-pr://\" opens a pull request.")
	fs.BoolVar(&re_export_skip_alt, "skip-alt", true, "Skip alternate geometry records.")
	fs.BoolVar(&re_export_only_if_changed, "only-if-changed", true, "Only write records whose contents change after export.")
	fs.BoolVar(&re_export_verbose, "verbose", false, "Enable verbose (debug) logging.")

	wof_writer.AddPullRequestFlags(fs, &re_export_access_token_uri, &re_export_pr_owner, &re_export_gh_fork)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Re-export every Who's On First record yielded by an iterator.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s repo re-export [options] iterator-source(N) iterator-source(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
```

* Calling `wof_writer.AddPullRequestFlags` adds `-gh-access-token-uri`, `-gh-pr-owner`, and `-gh-fork` consistently with the rest of `wof`, so the command works with `-writer-uri wof-pr://` out of the box.
* Notice the `snake_case` naming convention used throughout `go-whosonfirst` (see [House Style](../../HOUSESTYLE.md)).

---

## 3. Separate CLI wiring from core logic (`wof/repo/re_export.go`)

Put the configuration in an exported options struct and the work in an exported function (`ReExportWithOptions`). That keeps unit tests free of global flag state.

```go
type ReExportOptions struct {
	IteratorURI   string
	Sources       []string
	Exporter      export.Exporter
	Writer        go_writer.Writer
	SkipAlt       bool
	OnlyIfChanged bool
}
```

### `runReExport`: parse flags and construct collaborators

```go
func runReExport(ctx context.Context, args []string) error {

	fs := newReExportFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	sources := fs.Args()

	if re_export_verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	if len(sources) == 0 {
		return fmt.Errorf("At least one iterator source is required")
	}

	ex, err := export.NewExporter(ctx, re_export_exporter_uri)

	if err != nil {
		return fmt.Errorf("Failed to create exporter for '%s', %w", re_export_exporter_uri, err)
	}

	writers := cli_writer.NewWriterSet(re_export_access_token_uri, re_export_pr_owner, re_export_gh_fork)
	wr, err := writers.Writer(ctx, re_export_writer_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer for '%s', %w", re_export_writer_uri, err)
	}

	opts := &ReExportOptions{
		IteratorURI:   re_export_iterator_uri,
		Sources:       sources,
		Exporter:      ex,
		Writer:        wr,
		SkipAlt:       re_export_skip_alt,
		OnlyIfChanged: re_export_only_if_changed,
	}

	err = ReExportWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	// Writers are only closed on success so that a failure does not open a partial pull request
	return writers.Close(ctx)
}
```

* `fs.Parse(args)` parses the subcommand flags; `fs.Args()` returns the positional iterator sources.
* `export.NewExporter` turns the exporter URI into an `export.Exporter`.
* `cli_writer.NewWriterSet` wraps writer creation so `wof-pr://` receives the GitHub flags and writers are closed together.
* `writers.Close(ctx)` is intentionally **not** deferred: if `ReExportWithOptions` returns an error halfway through, we do not want a `wof-pr://` writer to open a partial pull request.

### `ReExportWithOptions`: iterate, export, write

```go
func ReExportWithOptions(ctx context.Context, opts *ReExportOptions) error {

	if opts.Exporter == nil {
		return fmt.Errorf("Exporter is required")
	}

	if opts.Writer == nil {
		return fmt.Errorf("Writer is required")
	}

	iter, err := iterate.NewIterator(ctx, opts.IteratorURI)

	if err != nil {
		return fmt.Errorf("Failed to create iterator for '%s', %w", opts.IteratorURI, err)
	}

	defer iter.Close()
```

* Validate required options upfront so programmatic callers get clear errors.
* Open the iterator from its URI and `defer iter.Close()` immediately.

Inside the iterator loop:

```go
	for rec, iter_err := range iter.Iterate(ctx, opts.Sources...) {

		if iter_err != nil {
			return fmt.Errorf("Iterator returned an error, %w", iter_err)
		}

		logger := slog.Default()
		logger = logger.With("path", rec.Path)

		is_alt, alt_err := uri.IsAltFile(rec.Path)

		if opts.SkipAlt && alt_err == nil && is_alt {
			rec.Body.Close()
			logger.Debug("Skipping alternate geometry record")
			continue
		}

		body, read_err := rec.ReadAllAndClose()

		if read_err != nil {
			return fmt.Errorf("Failed to read '%s', %w", rec.Path, read_err)
		}
```

* Never put `defer rec.Body.Close()` inside a `for` loop—it holds every file descriptor open until the function returns.
* If we skip an alternate geometry based on its filename, close `rec.Body` explicitly before `continue`.
* Otherwise read and close in one step with `rec.ReadAllAndClose()`.

For non-filename iterators (like `geojsonl://` or `sql://`), `uri.IsAltFile` returns an error, so we fall back to checking `properties.src:alt_label` on the bytes we just read:

```go
		if opts.SkipAlt && alt_err != nil {

			label, label_err := properties.AltLabel(body)

			if label_err != nil {
				return fmt.Errorf("Failed to check alt label for '%s', %w", rec.Path, label_err)
			}

			if label != "" {
				logger.Debug("Skipping alternate geometry record")
				continue
			}
		}
```

Finally, export the record, skip it if nothing changed (when `OnlyIfChanged` is `true`), prepare the writer with the original bytes, and write the result:

```go
		has_changes, exported_body, export_err := opts.Exporter.Export(ctx, body)

		if export_err != nil {
			return fmt.Errorf("Failed to export '%s', %w", rec.Path, export_err)
		}

		if opts.OnlyIfChanged && !has_changes {
			logger.Debug("No changes after export, skipping")
			continue
		}

		err = cli_writer.SetOriginal(ctx, opts.Writer, body)

		if err != nil {
			return fmt.Errorf("Failed to prepare writer for '%s', %w", rec.Path, err)
		}

		_, err = wof_writer.WriteBytes(ctx, opts.Writer, exported_body)

		if err != nil {
			return fmt.Errorf("Failed to write '%s', %w", rec.Path, err)
		}

		logger.Info("Re-exported record")
	}

	return nil
}
```

* `opts.Exporter.Export` returns `(has_changes, exported_body, err)`.
* `cli_writer.SetOriginal` lets `wof-pr://` know the record's original path and `wof:repo` (it is a no-op for local writers).
* `wof_writer.WriteBytes` derives the output path from the exported feature's `wof:id` and writes it to `opts.Writer`.

---

## 4. Write a self-contained test (`wof/repo/re_export_test.go`)

Because the work lives in `ReExportWithOptions`, tests use `t.TempDir()`, inline GeoJSON fixtures (including `"wof:repo"` and `"src:geom"` so the `whosonfirst://` exporter succeeds), and `fs://` / `directory://` URIs. No network access or global flag mutation is needed.

Run the test with the race detector:

```sh
go test -v -race ./wof/repo/...
```

---

## 5. Wire it into the `wof` binary (`app/wof/repo.go`)

Create a tiny file under `app/wof/` that blank-imports your package, guarded by a `no_<name>` build tag so trimmed binaries can exclude it:

```go
//go:build !no_repo

package wof

import (
	_ "github.com/whosonfirst/go-whosonfirst/v5/wof/repo"
)
```

Build and verify:

```sh
go build -o bin/wof ./cmd/wof
./bin/wof repo -h
./bin/wof repo re-export -h
```

See also: [House Style](../../HOUSESTYLE.md) and [Concepts](../../CONCEPTS.md).

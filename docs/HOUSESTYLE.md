# House Style

_Note: This document was originally written by machines. It has been reviewed and approved by humans._

This document captures the coding, layout, and documentation conventions used in `go-whosonfirst`. It is a guide for keeping new code consistent with the rest of the repository—boring, readable code is preferred over cleverness.

**Optimize for the person reading, debugging, and maintaining the code.** Prefer a few extra lines of straightforward code to a compact expression that requires the reader to unpack several operations.

These conventions apply equally to production code, tests, and code examples in documentation.

## Contents

* [Naming](#naming)
* [Readability and whitespace](#readability-and-whitespace)
* [Error handling](#error-handling)
* [Data structures and concurrency](#data-structures-and-concurrency)
* [Iterators, readers, writers, and exporters](#iterators-readers-writers-and-exporters)
* [Writing `wof` commands](#writing-wof-commands)
* [Query filtering](#query-filtering)
* [Testing](#testing)
* [Documentation](#documentation)

## Naming

* Use **`snake_case`** for local variables and package-level flag variables:

  ```go
  parent_id, err := properties.ParentId(body)
  iterator_uri := cli_reader.IteratorURI(propagate_iterator_uri, propagate_reader_uri)
  ```

* Keep standard Go `PascalCase` for exported types, functions, methods, and struct fields.
* Use short, plain names for loop and error variables (`err`, `rec`, `id`, `wr`, `ex`, `fs`, `qs`).

## Readability and whitespace

* Prefer **boring, straightforward code** over clever Go one-liners.
* Multiple lines and extra whitespace are encouraged. Leave a blank line after the opening brace of a function and between logical steps.
* Do not declare variables or make assignments in `if` or `switch` headers. Write the assignment on its own line, leave a blank line, then check the result:

  ```go
  body, err := rec.ReadAllAndClose()

  if err != nil {
      return fmt.Errorf("Failed to read '%s', %w", rec.Path, err)
  }
  ```

* Avoid chaining operations in a single expression. Give intermediate results names so each step can be inspected independently. For example, instead of testing `gjson.GetBytes(body, "wof:id").String() != expected` directly:

  ```go
  id_rsp := gjson.GetBytes(body, "wof:id")
  id := id_rsp.String()

  if id != expected {
      return fmt.Errorf("Expected ID %s, got %s", expected, id)
  }
  ```

* Prefer direct function calls over callbacks, maps of functions, or higher-order functions when the sequence of operations is known at compile time. Extract the shared steps and keep the differences explicit at each call site.
* Declare collections before iterating over them. Give the collection a name rather than putting a literal in the `range` clause:

  ```go
  keys := []string{
      "wof:supersedes",
      "wof:superseded_by",
  }

  for _, key := range keys {
      value := gjson.GetBytes(body, key)
      fmt.Println(key, value)
  }
  ```

* Add comments only where the intent isn't obvious (for example, why writers are only closed on success).

## Error handling

* Wrap returned errors with `%w` and start messages with a capital letter (commonly `"Failed to ..."` or `"Unable to ..."`):

  ```go
  return fmt.Errorf("Failed to create writer for '%s', %w", writer_uri, err)
  ```

* Do not silently ignore errors that affect control flow or correctness (including `iter.Close()` and `writers.Close(ctx)`).
* When multiple concurrent operations can fail, collect and return them with `errors.Join`.
* Return `ctx.Err()` when a context is canceled.

## Data structures and concurrency

* Prefer explicit initialization with `make(...)` and `new(...)`:

  ```go
  errs := make([]error, 0)
  visited := make(map[int64]bool)
  mu := new(sync.Mutex)
  wg := new(sync.WaitGroup)
  ```

* Use `sync.Mutex` rather than `sync.RWMutex` when you only ever call `Lock()` and `Unlock()`.
* Protect shared state accessed across iterator callbacks or goroutines with a mutex, and expose safe getters when callers may read counters concurrently (for example `Traveler.GetStep()`).

## Iterators, readers, writers, and exporters

* Drive iterators, readers, writers, exporters, and databases from **URI strings** so callers can swap local files, HTTP, databases, and pull-request writers without changing code.
* Always call `defer iter.Close()` after `iterate.NewIterator` (or close it explicitly before returning on error).
* When consuming an `iterate.Record` body as bytes, use `rec.ReadAllAndClose()`.
* Never put `defer rec.Body.Close()` inside a loop—close skipped bodies explicitly and use `ReadAllAndClose()` for bodies you read.
* When modifying records:
  1. Apply changes with `export.AssignPropertiesIfChanged` (ignores `wof:lastmodified`).
  2. Export edits with `export.ExportEdited(ctx, ex, original_body, new_body)`.
  3. Prepare the writer with `wof/writer.SetOriginal(ctx, wr, original_body)`.
  4. Write with `writer.WriteBytes(ctx, wr, exported_body)`.
* Manage CLI writers through `wof/writer.NewWriterSet` and call `writers.Close(ctx)` **only on success**, so a mid-run failure does not open a partial `wof-pr://` pull request.

## Writing `wof` commands

* Place each command in its own package under `wof/<name>/` with:
  * `doc.go` — package doc comment.
  * `flags.go` — `DefaultFlagSet() *flag.FlagSet` using `github.com/sfomuseum/go-flags/flagset`.
  * `<name>.go` — `wof.Command` implementation registered in `init()` via `wof.RegisterCommand`, with logic in an exported `...WithOptions` function for testability.
  * `<name>_test.go` — focused unit tests.
  * `README.md` — concise description, `-h` output, and examples.
* For grouped subcommands (like `wof dist`, `wof travel`, `wof parent`, and `wof merge`), add a `command.go` that dispatches via a `map[string]func(context.Context, []string) error`.
* Wire each top-level command into `app/wof/<name>.go` with a `//go:build !no_<name>` guard so trimmed binaries can exclude it.
* Keep package-level flag variable names prefixed with the subcommand name when multiple subcommands share a package (for example `csv_reader_uri`, `fc_reader_uri`).

## Query filtering

* For filtering records in CLI tools, use `github.com/aaronland/go-json-query` (`query.QueryFlags`, `-query`, `-query-mode` with `ALL`/`ANY`) rather than requiring complex query parameters embedded in `-iterator-uri`.
* When a command both selects starting records and walks descendants, keep filtering flags separate (for example `-query` vs `-descendant-query`) and document that skipping an intermediate record stops propagation beneath it.

## Testing

* Keep tests self-contained using `t.TempDir()`, minimal inline GeoJSON fixtures, and local `fs://` / `repo://` readers and writers (or tiny in-memory fakes).
* Include `"wof:repo"` and `"src:geom"` on fixtures passed through the `whosonfirst://` exporter.
* Run relevant package tests with the race detector:

  ```sh
  go test -race ./path/to/package/...
  ```

## Documentation

* Write concept docs in `docs/<TOPIC>.md` in plain, accessible language, followed by concise Go examples and summary tables.
* Link new docs from `docs/README.md`.
* Keep command `README.md` files next to their code under `wof/<name>/README.md`.

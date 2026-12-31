package repo

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// PropertyFixer inspects a single gjson.Result and returns a replacement value and true when its JSON encoding
// should be changed. It returns false and a nil error when the value is already valid or absent.
type PropertyFixer func(gjson.Result) (any, bool, error)

// TypeRule pairs a gjson path with the PropertyFixer used to check and coerce values at that path.
type TypeRule struct {
	// Path is the gjson path to inspect.
	Path string
	// Fixer inspects the value at Path and optionally returns a replacement value.
	Fixer PropertyFixer
}

// FixTypesOptions configures FixTypesWithOptions.
type FixTypesOptions struct {
	// IteratorURI selects the iterator used to walk Sources.
	IteratorURI string
	// Sources are the iterator source URIs to scan.
	Sources []string
	// Writer receives modified records when WriterFunc is nil. The caller is responsible for closing it.
	Writer go_writer.Writer
	// WriterFunc, if non-nil, returns the writer to use for a given source, record path, and original body.
	// It is called lazily only for records that actually change. The caller is responsible for closing returned writers.
	WriterFunc func(context.Context, string, string, []byte) (go_writer.Writer, error)
	// Exporter is used to export modified records when Export is true.
	Exporter export.Exporter
	// Export, if true, runs Exporter.ExportEdited on modified records before writing.
	Export bool
	// Strict, if true, stops and returns an error when a fixer fails to parse a value.
	Strict bool
	// Rules defines the path/fixer checks to apply. If empty, DefaultTypeRules is used.
	Rules []TypeRule
}

// FixTypesResult summarizes the records scanned and modified by FixTypesWithOptions.
type FixTypesResult struct {
	// Seen is the number of records scanned.
	Seen int64
	// Fixed is the number of records with at least one coerced value.
	Fixed int64
	// Errors is the number of non-fatal parse errors logged when Strict is false.
	Errors int64
	// FixedSources is the sorted list of unique iterator sources where at least one record was fixed.
	FixedSources []string
}

// DefaultTypeRules returns the default type-fixing rules for integer identifier fields.
func DefaultTypeRules() []TypeRule {

	rules := []TypeRule{
		{Path: "id", Fixer: FixInt64},
		{Path: "properties.wof:id", Fixer: FixInt64},
		{Path: "properties.wof:parent_id", Fixer: FixInt64},
	}

	return rules
}

// FixInt64 coerces a string-encoded base-10 integer into an int64.
func FixInt64(rsp gjson.Result) (any, bool, error) {

	if !rsp.Exists() || rsp.Type != gjson.String {
		return nil, false, nil
	}

	str_val := strings.TrimSpace(rsp.String())

	val, err := strconv.ParseInt(str_val, 10, 64)

	if err != nil {
		return nil, false, fmt.Errorf("Failed to parse '%s' as int64, %w", str_val, err)
	}

	return val, true, nil
}

// FixFloat64 coerces a string-encoded floating point number into a float64.
func FixFloat64(rsp gjson.Result) (any, bool, error) {

	if !rsp.Exists() || rsp.Type != gjson.String {
		return nil, false, nil
	}

	str_val := strings.TrimSpace(rsp.String())

	val, err := strconv.ParseFloat(str_val, 64)

	if err != nil {
		return nil, false, fmt.Errorf("Failed to parse '%s' as float64, %w", str_val, err)
	}

	return val, true, nil
}

// BuildTypeRules constructs TypeRule entries from string path lists. If both lists are empty, DefaultTypeRules is returned.
func BuildTypeRules(int_paths []string, float_paths []string) []TypeRule {

	if len(int_paths) == 0 && len(float_paths) == 0 {
		return DefaultTypeRules()
	}

	rules := make([]TypeRule, 0, len(int_paths)+len(float_paths))

	for _, p := range int_paths {
		rules = append(rules, TypeRule{Path: p, Fixer: FixInt64})
	}

	for _, p := range float_paths {
		rules = append(rules, TypeRule{Path: p, Fixer: FixFloat64})
	}

	return rules
}

// runFixTypes parses 'args' using newFixTypesFlagSet, builds the writer (and optional exporter), and runs FixTypesWithOptions.
func runFixTypes(ctx context.Context, args []string) error {

	fs := newFixTypesFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	sources := fs.Args()

	if fix_types_verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	if len(sources) == 0 {
		return fmt.Errorf("At least one iterator source is required")
	}

	var ex export.Exporter

	if fix_types_export {

		exporter_inst, ex_err := export.NewExporter(ctx, fix_types_exporter_uri)

		if ex_err != nil {
			return fmt.Errorf("Failed to create exporter for '%s', %w", fix_types_exporter_uri, ex_err)
		}

		ex = exporter_inst
	}

	writers := cli_writer.NewWriterSet(fix_types_access_token_uri, fix_types_pr_owner, fix_types_gh_fork)
	wr, wr_fn, err := buildFixTypesWriter(ctx, writers, fix_types_writer_uri)

	if err != nil {
		return fmt.Errorf("Failed to configure writer for '%s', %w", fix_types_writer_uri, err)
	}

	int_paths := appendIntPaths(fix_types_int_paths, fix_types_fix_ids)
	rules := BuildTypeRules(int_paths, fix_types_float_paths)

	opts := &FixTypesOptions{
		IteratorURI: fix_types_iterator_uri,
		Sources:     sources,
		Writer:      wr,
		WriterFunc:  wr_fn,
		Exporter:    ex,
		Export:      fix_types_export,
		Strict:      fix_types_strict,
		Rules:       rules,
	}

	result, err := FixTypesWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	slog.Info("Finished scanning records", "seen", result.Seen, "fixed", result.Fixed, "errors", result.Errors, "fixed_sources", len(result.FixedSources))

	for _, src := range result.FixedSources {
		slog.Info("Fixed source", "source", src)
	}

	// Writers are only closed on success so that a failure does not open a partial pull request
	return writers.Close(ctx)
}

// buildFixTypesWriter returns either a single writer or, when raw_uri contains "{source}", a lazy WriterFunc
// that expands "{source}" to the current iterator source and caches writers in writers.
func buildFixTypesWriter(ctx context.Context, writers *cli_writer.WriterSet, raw_uri string) (go_writer.Writer, func(context.Context, string, string, []byte) (go_writer.Writer, error), error) {

	if !strings.Contains(raw_uri, "{source}") {

		wr, err := writers.Writer(ctx, raw_uri)

		if err != nil {
			return nil, nil, fmt.Errorf("Failed to create writer for '%s', %w", raw_uri, err)
		}

		return wr, nil, nil
	}

	wr_fn := func(cb_ctx context.Context, src string, path string, body []byte) (go_writer.Writer, error) {

		target_uri := strings.ReplaceAll(raw_uri, "{source}", src)

		wr, err := writers.Writer(cb_ctx, target_uri)

		if err != nil {
			return nil, fmt.Errorf("Failed to create writer for '%s', %w", target_uri, err)
		}

		return wr, nil
	}

	return nil, wr_fn, nil
}

// appendIntPaths returns a copy of paths, appending the standard ID paths when fix_ids is true.
func appendIntPaths(paths []string, fix_ids bool) []string {

	result := make([]string, 0, len(paths)+3)

	for _, p := range paths {

		if !slices.Contains(result, p) {
			result = append(result, p)
		}
	}

	if !fix_ids {
		return result
	}

	id_paths := []string{
		"id",
		"properties.wof:id",
		"properties.wof:parent_id",
	}

	for _, p := range id_paths {

		if !slices.Contains(result, p) {
			result = append(result, p)
		}
	}

	return result
}

// FixTypesWithOptions scans records from opts.Sources using opts.IteratorURI and applies opts.Rules using
// gjson.GetManyBytes so clean records are skipped without parsing geometry.
func FixTypesWithOptions(ctx context.Context, opts *FixTypesOptions) (*FixTypesResult, error) {

	if opts.Writer == nil && opts.WriterFunc == nil {
		return nil, fmt.Errorf("Writer or WriterFunc is required")
	}

	if opts.Export && opts.Exporter == nil {
		return nil, fmt.Errorf("Exporter is required when Export is true")
	}

	rules := opts.Rules

	if len(rules) == 0 {
		rules = DefaultTypeRules()
	}

	paths := make([]string, len(rules))

	for i, r := range rules {
		paths[i] = r.Path
	}

	var seen_count atomic.Int64
	var fixed_count atomic.Int64
	var error_count atomic.Int64

	sources_mu := new(sync.Mutex)
	fixed_sources := make(map[string]bool)

	iter, err := iterate.NewIterator(ctx, opts.IteratorURI)

	if err != nil {
		return nil, fmt.Errorf("Failed to create iterator for '%s', %w", opts.IteratorURI, err)
	}

	defer iter.Close()

	// Iterate per source so each fixed record can be attributed to its exact iterator source.
	for _, src := range opts.Sources {

		for rec, iter_err := range iter.Iterate(ctx, src) {

			if iter_err != nil {
				return nil, fmt.Errorf("Iterator returned an error for '%s', %w", src, iter_err)
			}

			body, read_err := rec.ReadAllAndClose()

			if read_err != nil {
				return nil, fmt.Errorf("Failed to read '%s', %w", rec.Path, read_err)
			}

			seen_count.Add(1)

			results := gjson.GetManyBytes(body, paths...)

			changed := false
			new_body := body

			for i, rsp := range results {

				rule := rules[i]

				new_val, needs_fix, fix_err := rule.Fixer(rsp)

				if fix_err != nil {

					error_count.Add(1)

					if opts.Strict {
						return nil, fmt.Errorf("Failed to fix '%s' in '%s', %w", rule.Path, rec.Path, fix_err)
					}

					slog.Warn("Skipping unparseable value", "path", rec.Path, "field", rule.Path, "error", fix_err)
					continue
				}

				if !needs_fix {
					continue
				}

				updated_body, set_err := sjson.SetBytes(new_body, rule.Path, new_val)

				if set_err != nil {
					return nil, fmt.Errorf("Failed to set '%s' in '%s', %w", rule.Path, rec.Path, set_err)
				}

				new_body = updated_body
				changed = true
			}

			if !changed {
				continue
			}

			to_write := new_body

			if opts.Export {

				_, exported_body, export_err := export.ExportEdited(ctx, opts.Exporter, body, new_body)

				if export_err != nil {
					return nil, fmt.Errorf("Failed to export '%s', %w", rec.Path, export_err)
				}

				to_write = exported_body
			}

			wr := opts.Writer

			if opts.WriterFunc != nil {

				resolved_wr, wr_err := opts.WriterFunc(ctx, src, rec.Path, body)

				if wr_err != nil {
					return nil, fmt.Errorf("Failed to resolve writer for '%s' (%s), %w", rec.Path, src, wr_err)
				}

				wr = resolved_wr
			}

			err = cli_writer.SetOriginal(ctx, wr, body)

			if err != nil {
				return nil, fmt.Errorf("Failed to prepare writer for '%s', %w", rec.Path, err)
			}

			if opts.Export {
				_, err = wof_writer.WriteBytes(ctx, wr, to_write)
			} else {

				// Write directly so -export=false does not invoke wof_writer.WriteBytes's default exporter.
				rel_path, path_err := relPathForRecord(rec.Path, to_write)

				if path_err != nil {
					return nil, fmt.Errorf("Failed to derive output path for '%s', %w", rec.Path, path_err)
				}

				_, err = wr.Write(ctx, rel_path, bytes.NewReader(to_write))
			}

			if err != nil {
				return nil, fmt.Errorf("Failed to write '%s', %w", rec.Path, err)
			}

			fixed_count.Add(1)

			sources_mu.Lock()
			fixed_sources[src] = true
			sources_mu.Unlock()

			slog.Info("Fixed types", "path", rec.Path, "source", src)
		}
	}

	res := &FixTypesResult{
		Seen:         seen_count.Load(),
		Fixed:        fixed_count.Load(),
		Errors:       error_count.Load(),
		FixedSources: slices.Sorted(maps.Keys(fixed_sources)),
	}

	return res, nil
}

// relPathForRecord derives the WOF relative output path from rec_path, falling back to properties.wof:id in body.
func relPathForRecord(rec_path string, body []byte) (string, error) {

	id, uri_args, err := uri.ParseURI(rec_path)

	if err == nil {
		return uri.Id2RelPath(id, uri_args)
	}

	id_rsp := gjson.GetBytes(body, "properties.wof:id")

	if !id_rsp.Exists() {
		return "", fmt.Errorf("Unable to determine wof:id for '%s'", rec_path)
	}

	return uri.Id2RelPath(id_rsp.Int(), uri.NewDefaultURIArgs())
}

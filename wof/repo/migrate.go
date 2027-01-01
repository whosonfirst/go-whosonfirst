package repo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"

	"github.com/aaronland/go-json-query"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// MigrateOptions configures MigrateWithOptions.
type MigrateOptions struct {
	// IteratorURI selects the repo:// iterator used to walk SourceRepo.
	IteratorURI string

	// SourceRepo is the path to the local source Who's On First repository root.
	SourceRepo string

	// TargetRepo is the path to the local target Who's On First repository root.
	TargetRepo string

	// Exporter prepares each record before it is written to TargetRepo.
	Exporter export.Exporter

	// Writer receives migrated records. If nil, a repo:// writer for TargetRepo is created.
	Writer go_writer.Writer

	// QuerySet, if non-nil, filters which records are migrated. Non-matching records remain in SourceRepo.
	QuerySet *query.QuerySet

	// DryRun, if true, previews migrations without writing to TargetRepo or deleting from SourceRepo.
	DryRun bool
}

// MigrateResult summarizes the records scanned and migrated by MigrateWithOptions.
type MigrateResult struct {
	// Seen is the total number of records yielded by the source iterator.
	Seen int64

	// Migrated is the number of records migrated (or that would be migrated in a dry run).
	Migrated int64

	// Skipped is the number of records excluded by QuerySet.
	Skipped int64
}

// runMigrate parses 'args' using newMigrateFlagSet, builds the exporter and writer, and runs MigrateWithOptions.
func runMigrate(ctx context.Context, args []string) error {

	fs := newMigrateFlagSet()
	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if migrate_verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	positional := fs.Args()

	if len(positional) == 0 {
		return fmt.Errorf("Expected at least one source repository")
	}

	if target_repo == "" {
		return fmt.Errorf("Missing required -target flag")
	}

	ex, err := export.NewExporter(ctx, migrate_exporter_uri)

	if err != nil {
		return fmt.Errorf("Failed to create exporter for '%s', %w", migrate_exporter_uri, err)
	}

	target_abs, err := filepath.Abs(target_repo)

	if err != nil {
		return fmt.Errorf("Failed to resolve target repository '%s', %w", target_repo, err)
	}

	writer_url := &url.URL{
		Scheme: "repo",
		Path:   filepath.ToSlash(target_abs),
	}

	writer_uri := writer_url.String()

	var wr go_writer.Writer
	writers := cli_writer.NewWriterSet("", "", false)

	if !migrate_dry_run {

		resolved_wr, wr_err := writers.Writer(ctx, writer_uri)

		if wr_err != nil {
			return fmt.Errorf("Failed to create writer for '%s', %w", writer_uri, wr_err)
		}

		wr = resolved_wr
	}

	if migrate_deprecated {

		err = migrate_queries.Set("properties.edtf:deprecated=.*")

		if err != nil {
			return fmt.Errorf("Failed to configure deprecated query filter, %w", err)
		}
	}

	var qs *query.QuerySet

	if len(migrate_queries) > 0 {

		qs = &query.QuerySet{
			Queries: migrate_queries,
			Mode:    migrate_query_mode,
		}
	}

	for _, source_repo := range positional {

		logger := slog.Default()
		logger = logger.With("source", source_repo)

		opts := &MigrateOptions{
			IteratorURI: migrate_iterator_uri,
			SourceRepo:  source_repo,
			TargetRepo:  target_abs,
			Exporter:    ex,
			Writer:      wr,
			QuerySet:    qs,
			DryRun:      migrate_dry_run,
		}

		result, err := MigrateWithOptions(ctx, opts)

		if err != nil {
			logger.Error("Failed to migrate", "error", err)
			return err
		}

		if opts.DryRun {
			logger.Info("Dry-run complete", "seen", result.Seen, "would_migrate", result.Migrated, "skipped", result.Skipped)
			continue
		}

		logger.Info("Migration complete", "seen", result.Seen, "migrated", result.Migrated, "skipped", result.Skipped)
	}

	return writers.Close(ctx)
}

// MigrateWithOptions copies matching records from opts.SourceRepo to opts.TargetRepo,
// updates wof:repo and wof:repo_previous, and removes each migrated file from opts.SourceRepo
// only after the target write succeeds.
func MigrateWithOptions(ctx context.Context, opts *MigrateOptions) (res *MigrateResult, err error) {

	iterator_uri := opts.IteratorURI

	if iterator_uri == "" {
		iterator_uri = "repo://"
	}

	parsed_iter, err := url.Parse(iterator_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse iterator URI '%s', %w", iterator_uri, err)
	}

	if parsed_iter.Scheme != "repo" {
		return nil, fmt.Errorf("Expected a repo:// iterator URI, got '%s'", iterator_uri)
	}

	if opts.SourceRepo == "" || opts.TargetRepo == "" {
		return nil, fmt.Errorf("Both source and target repository paths are required")
	}

	source_abs, err := filepath.Abs(opts.SourceRepo)

	if err != nil {
		return nil, fmt.Errorf("Failed to resolve source repository '%s', %w", opts.SourceRepo, err)
	}

	target_abs, err := filepath.Abs(opts.TargetRepo)

	if err != nil {
		return nil, fmt.Errorf("Failed to resolve target repository '%s', %w", opts.TargetRepo, err)
	}

	if source_abs == target_abs {
		return nil, fmt.Errorf("Source and target repositories must be different directories: '%s'", source_abs)
	}

	err = ensureDirectory(source_abs, "source")

	if err != nil {
		return nil, err
	}

	err = ensureDirectory(target_abs, "target")

	if err != nil {
		return nil, err
	}

	if opts.Exporter == nil {
		return nil, fmt.Errorf("Exporter is required")
	}

	if !opts.DryRun && opts.Writer == nil {
		return nil, fmt.Errorf("Writer is required when DryRun is false")
	}

	target_repo_name := filepath.Base(target_abs)

	var source_root *os.Root

	if !opts.DryRun {
		source_data := filepath.Join(source_abs, "data")
		opened_root, open_err := os.OpenRoot(source_data)

		if open_err != nil {
			return nil, fmt.Errorf("Failed to open source data directory '%s', %w", source_data, open_err)
		}

		source_root = opened_root
		defer func() {
			close_err := source_root.Close()
			err = errors.Join(err, close_err)
		}()
	}

	iter, err := iterate.NewIterator(ctx, iterator_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to create iterator for '%s', %w", iterator_uri, err)
	}

	defer func() {
		close_err := iter.Close()
		err = errors.Join(err, close_err)
	}()

	res = new(MigrateResult)
	records := iter.Iterate(ctx, source_abs)

	for rec, iter_err := range records {

		if iter_err != nil {
			return res, fmt.Errorf("Iterator returned an error for '%s', %w", source_abs, iter_err)
		}

		ctx_err := ctx.Err()

		if ctx_err != nil {
			return res, ctx_err
		}

		body, read_err := rec.ReadAllAndClose()

		if read_err != nil {
			return res, fmt.Errorf("Failed to read '%s', %w", rec.Path, read_err)
		}

		res.Seen++

		if opts.QuerySet != nil {
			matches, match_err := query.Matches(ctx, opts.QuerySet, body)

			if match_err != nil {
				return res, fmt.Errorf("Failed to evaluate query for '%s', %w", rec.Path, match_err)
			}

			if !matches {
				res.Skipped++
				continue
			}
		}

		updates := buildRepoUpdates(body, target_repo_name)
		_, new_body, assign_err := export.AssignPropertiesIfChanged(ctx, body, updates)

		if assign_err != nil {
			return res, fmt.Errorf("Failed to assign repository properties for '%s', %w", rec.Path, assign_err)
		}

		_, exported_body, export_err := export.ExportEdited(ctx, opts.Exporter, body, new_body)

		if export_err != nil {
			return res, fmt.Errorf("Failed to export '%s', %w", rec.Path, export_err)
		}

		logger := slog.Default()
		logger = logger.With("path", rec.Path, "target_repo", target_repo_name)

		if opts.DryRun {
			res.Migrated++
			logger.Info("[DRY-RUN] Would migrate record")
			continue
		}

		err = cli_writer.SetOriginal(ctx, opts.Writer, body)

		if err != nil {
			return res, fmt.Errorf("Failed to prepare writer for '%s', %w", rec.Path, err)
		}

		_, write_err := wof_writer.WriteBytes(ctx, opts.Writer, exported_body)

		if write_err != nil {
			return res, fmt.Errorf("Failed to write '%s' to target repository, %w", rec.Path, write_err)
		}

		remove_err := source_root.Remove(rec.Path)

		if remove_err != nil {
			return res, fmt.Errorf("Wrote '%s' to target repository, but failed to remove source file, %w", rec.Path, remove_err)
		}

		res.Migrated++
		logger.Info("Migrated record")
	}

	return res, ctx.Err()
}

func ensureDirectory(path string, label string) error {

	info, err := os.Stat(path)

	if err != nil {
		return fmt.Errorf("Failed to inspect %s repository '%s', %w", label, path, err)
	}

	if !info.IsDir() {
		return fmt.Errorf("Expected %s repository '%s' to be a directory", label, path)
	}

	return nil
}

// buildRepoUpdates returns property updates setting wof:repo to target_repo_name
// and appending the prior wof:repo value to wof:repo_previous when it differs.
func buildRepoUpdates(body []byte, target_repo_name string) map[string]any {

	updates := make(map[string]any)
	updates["properties.wof:repo"] = target_repo_name

	old_repo_rsp := gjson.GetBytes(body, "properties.wof:repo")
	old_repo := old_repo_rsp.String()

	previous_repos := make([]string, 0)
	prev_rsp := gjson.GetBytes(body, "properties.wof:repo_previous")

	if prev_rsp.IsArray() {
		items := prev_rsp.Array()

		for _, item := range items {
			val := item.String()

			if val != "" {
				previous_repos = append(previous_repos, val)
			}
		}
	} else if prev_rsp.Type == gjson.String {
		val := prev_rsp.String()

		if val != "" {
			previous_repos = append(previous_repos, val)
		}
	}

	if old_repo != "" && old_repo != target_repo_name {
		is_last := len(previous_repos) > 0 && previous_repos[len(previous_repos)-1] == old_repo

		if !is_last {
			previous_repos = append(previous_repos, old_repo)
		}
	}

	if len(previous_repos) > 0 {
		updates["properties.wof:repo_previous"] = previous_repos
	}

	return updates
}

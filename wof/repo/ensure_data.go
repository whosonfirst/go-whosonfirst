package repo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// EnsureDataOptions configures EnsureDataWithOptions.
type EnsureDataOptions struct {
	// Paths are the repository root directories to check. Defaults to ["."] when empty.
	Paths []string
	// Filename is the placeholder file created inside an empty data/ directory. Defaults to ".gitkeep".
	Filename string
	// RemovePlaceholder, if true, removes the placeholder file when other entries exist in data/.
	RemovePlaceholder bool
	// DryRun, if true, logs intended actions without modifying the filesystem.
	DryRun bool
}

// EnsureDataResult summarizes the repositories checked and updated by EnsureDataWithOptions.
type EnsureDataResult struct {
	// Checked is the number of repository paths inspected.
	Checked int64
	// UpdatedRepos is the sorted list of unique repository paths that were updated (or would be updated in dry-run mode).
	UpdatedRepos []string
}

// runEnsureData parses 'args' using newEnsureDataFlagSet and runs EnsureDataWithOptions.
func runEnsureData(ctx context.Context, args []string) error {

	fs := newEnsureDataFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if ensure_data_verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	paths := fs.Args()

	if len(paths) == 0 {
		paths = []string{"."}
	}

	opts := &EnsureDataOptions{
		Paths:             paths,
		Filename:          ensure_data_filename,
		RemovePlaceholder: ensure_data_remove_placeholder,
		DryRun:            ensure_data_dry_run,
	}

	result, err := EnsureDataWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	slog.Info("Finished checking repositories", "checked", result.Checked, "updated", len(result.UpdatedRepos))

	for _, repo_path := range result.UpdatedRepos {
		slog.Info("Updated repo", "repo", repo_path)
	}

	return nil
}

// EnsureDataWithOptions ensures that each repository in opts.Paths has a data/ directory containing either
// existing entries or a placeholder file so Git tracks the directory.
func EnsureDataWithOptions(ctx context.Context, opts *EnsureDataOptions) (*EnsureDataResult, error) {

	if opts == nil {
		return nil, fmt.Errorf("EnsureDataOptions is required")
	}

	paths := opts.Paths

	if len(paths) == 0 {
		paths = []string{"."}
	}

	filename := strings.TrimSpace(opts.Filename)

	if filename == "" {
		filename = ".gitkeep"
	}

	checked := int64(0)
	updated_repos := make(map[string]bool)

	for _, repo_path := range paths {

		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		updated, err := ensureRepoDataDir(repo_path, filename, opts.RemovePlaceholder, opts.DryRun)

		if err != nil {
			return nil, fmt.Errorf("Failed to ensure data directory for '%s', %w", repo_path, err)
		}

		checked += 1

		if updated {
			updated_repos[repo_path] = true
		}
	}

	res := &EnsureDataResult{
		Checked:      checked,
		UpdatedRepos: slices.Sorted(maps.Keys(updated_repos)),
	}

	return res, nil
}

func ensureRepoDataDir(repo_path string, filename string, remove_placeholder bool, dry_run bool) (bool, error) {

	data_dir := filepath.Join(repo_path, "data")
	placeholder_path := filepath.Join(data_dir, filename)

	info, err := os.Stat(data_dir)

	if err != nil {

		if !errors.Is(err, os.ErrNotExist) {
			return false, fmt.Errorf("Failed to stat '%s', %w", data_dir, err)
		}

		if dry_run {
			slog.Info("Would create data directory and placeholder", "data_dir", data_dir, "placeholder", placeholder_path)
			return true, nil
		}

		mkdir_err := os.MkdirAll(data_dir, 0755)

		if mkdir_err != nil {
			return false, fmt.Errorf("Failed to create '%s', %w", data_dir, mkdir_err)
		}

		write_err := os.WriteFile(placeholder_path, []byte{}, 0644)

		if write_err != nil {
			return false, fmt.Errorf("Failed to write placeholder '%s', %w", placeholder_path, write_err)
		}

		slog.Info("Created data directory and placeholder", "data_dir", data_dir, "placeholder", placeholder_path)
		return true, nil
	}

	if !info.IsDir() {
		return false, fmt.Errorf("'%s' exists and is not a directory", data_dir)
	}

	entries, err := os.ReadDir(data_dir)

	if err != nil {
		return false, fmt.Errorf("Failed to read directory '%s', %w", data_dir, err)
	}

	if len(entries) == 0 {

		if dry_run {
			slog.Info("Would create placeholder", "placeholder", placeholder_path)
			return true, nil
		}

		write_err := os.WriteFile(placeholder_path, []byte{}, 0644)

		if write_err != nil {
			return false, fmt.Errorf("Failed to write placeholder '%s', %w", placeholder_path, write_err)
		}

		slog.Info("Created placeholder in empty data directory", "placeholder", placeholder_path)
		return true, nil
	}

	if !remove_placeholder {
		slog.Debug("Data directory already populated", "data_dir", data_dir, "entries", len(entries))
		return false, nil
	}

	has_placeholder := false
	has_other := false

	for _, entry := range entries {

		if entry.Name() == filename {
			has_placeholder = true
			continue
		}

		has_other = true
	}

	if !has_placeholder || !has_other {
		return false, nil
	}

	if dry_run {
		slog.Info("Would remove placeholder", "placeholder", placeholder_path)
		return true, nil
	}

	rm_err := os.Remove(placeholder_path)

	if rm_err != nil {
		return false, fmt.Errorf("Failed to remove placeholder '%s', %w", placeholder_path, rm_err)
	}

	slog.Info("Removed placeholder from populated data directory", "placeholder", placeholder_path)
	return true, nil
}

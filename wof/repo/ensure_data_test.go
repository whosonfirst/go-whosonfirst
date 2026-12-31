package repo

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestEnsureDataCreatesDirAndPlaceholder(t *testing.T) {

	ctx := context.Background()
	repo_dir := t.TempDir()

	opts := &EnsureDataOptions{
		Paths: []string{repo_dir, repo_dir},
	}

	res, err := EnsureDataWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("EnsureDataWithOptions failed, %v", err)
	}

	if res.Checked != 2 || !slices.Equal(res.UpdatedRepos, []string{repo_dir}) {
		t.Fatalf("Unexpected result: %+v", res)
	}

	placeholder_path := filepath.Join(repo_dir, "data", ".gitkeep")
	info, err := os.Stat(placeholder_path)

	if err != nil {
		t.Fatalf("Expected placeholder '%s' to exist, %v", placeholder_path, err)
	}

	if info.Size() != 0 {
		t.Fatalf("Expected empty placeholder file, got %d bytes", info.Size())
	}

	// Running a second time should be a no-op.
	res, err = EnsureDataWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("Second EnsureDataWithOptions failed, %v", err)
	}

	if len(res.UpdatedRepos) != 0 {
		t.Fatalf("Expected no updated repos on second run, got %v", res.UpdatedRepos)
	}
}

func TestEnsureDataRemovePlaceholder(t *testing.T) {

	ctx := context.Background()
	repo_dir := t.TempDir()
	data_dir := filepath.Join(repo_dir, "data")

	err := os.MkdirAll(data_dir, 0755)

	if err != nil {
		t.Fatalf("Failed to create data dir, %v", err)
	}

	placeholder_path := filepath.Join(data_dir, ".gitkeep")
	err = os.WriteFile(placeholder_path, []byte{}, 0644)

	if err != nil {
		t.Fatalf("Failed to write placeholder, %v", err)
	}

	record_path := filepath.Join(data_dir, "100.geojson")
	err = os.WriteFile(record_path, []byte(`{}`), 0644)

	if err != nil {
		t.Fatalf("Failed to write record, %v", err)
	}

	opts := &EnsureDataOptions{
		Paths:             []string{repo_dir},
		RemovePlaceholder: true,
	}

	res, err := EnsureDataWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("EnsureDataWithOptions failed, %v", err)
	}

	if !slices.Equal(res.UpdatedRepos, []string{repo_dir}) {
		t.Fatalf("Expected updated repo [%s], got %v", repo_dir, res.UpdatedRepos)
	}

	_, err = os.Stat(placeholder_path)

	if err == nil {
		t.Fatalf("Expected placeholder to be removed when other entries exist")
	}

	_, err = os.Stat(record_path)

	if err != nil {
		t.Fatalf("Expected existing record to remain, %v", err)
	}
}

func TestEnsureDataRejectsRegularFile(t *testing.T) {

	ctx := context.Background()
	repo_dir := t.TempDir()
	data_path := filepath.Join(repo_dir, "data")

	err := os.WriteFile(data_path, []byte("not a dir"), 0644)

	if err != nil {
		t.Fatalf("Failed to write file, %v", err)
	}

	opts := &EnsureDataOptions{
		Paths: []string{repo_dir},
	}

	_, err = EnsureDataWithOptions(ctx, opts)

	if err == nil {
		t.Fatal("Expected error when data path is a regular file")
	}
}

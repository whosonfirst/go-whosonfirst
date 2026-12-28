package database

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestIndexDatabaseWithFSWalkError(t *testing.T) {

	ctx := context.Background()

	db, err := NewNullSpatialDatabase(ctx, "null://")

	if err != nil {
		t.Fatalf("Failed to create database, %v", err)
	}

	missing_fs := os.DirFS(filepath.Join(t.TempDir(), "missing"))

	err = IndexDatabaseWithFS(ctx, db, missing_fs)

	if err == nil {
		t.Fatal("Expected an error walking a missing directory")
	}
}

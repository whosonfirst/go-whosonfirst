package main

import (
	"archive/tar"
	"compress/gzip"
	"context"
	gosql "database/sql"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"

	_ "github.com/whosonfirst/go-whosonfirst/v5/database/sql"

	"github.com/sfomuseum/go-csvdict/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer/sql"
)

func main() {

	database_uri := flag.String("database-uri", "sql://sqlite?dsn=:memory:", "...")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Loads archived finding aid CSV data into a SQL database.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	archives := flag.Args()

	ctx := context.Background()

	db, _, err := sql.CreateDB(ctx, *database_uri)

	if err != nil {
		log.Fatalf("Failed to create database, %v", err)
	}

	for _, path := range archives {

		err := processArchive(ctx, path, db)

		if err != nil {
			log.Fatalf("Failed to process %s, %v", path, err)
		}
	}
}

// processArchive opens the finding aid archive at path and passes it to processArchiveWithReader.
func processArchive(ctx context.Context, path string, db *gosql.DB) error {

	f, err := os.Open(path)

	if err != nil {
		return fmt.Errorf("Failed to open archive %s, %w", path, err)
	}

	defer f.Close()

	return processArchiveWithReader(ctx, f, db)
}

// processArchiveWithReader reads a gzipped tar finding aid archive from r and adds the contents of its
// sources and catalog CSV files to db, in a single transaction. A repository already listed in db keeps
// its ID, and the archive's catalog rows are changed to use it.
func processArchiveWithReader(ctx context.Context, r io.Reader, db *gosql.DB) error {

	gzip_r, err := gzip.NewReader(r)

	if err != nil {
		return fmt.Errorf("Failed to unzip archive, %w", err)
	}

	tar_r := tar.NewReader(gzip_r)

	tx, err := db.BeginTx(ctx, nil)

	if err != nil {
		return fmt.Errorf("Failed to begin transaction, %w", err)
	}

	// This does nothing once the transaction has been committed
	defer tx.Rollback()

	// The catalog comes first in an archive but its repository IDs can't be translated until the sources
	// have been read, so set it aside
	catalog, err := os.CreateTemp("", "catalog")

	if err != nil {
		return fmt.Errorf("Failed to create temporary file, %w", err)
	}

	defer os.Remove(catalog.Name())
	defer catalog.Close()

	// Maps the repository IDs in the archive to the ones in db
	repo_ids := make(map[int64]int64)
	has_catalog := false

	for {

		header, err := tar_r.Next()

		if err == io.EOF {
			break
		}

		if err != nil {
			return fmt.Errorf("Failed to read archive, %w", err)
		}

		// Account for 0-length CSV files (repos with no records)

		if header.Size == 0 {
			continue
		}

		switch header.Name {
		case "sources.csv":
			err = processSources(ctx, tar_r, tx, repo_ids)
		case "catalog.csv":
			has_catalog = true
			_, err = io.Copy(catalog, tar_r)
		default:
			// pass
		}

		if err != nil {
			return fmt.Errorf("Failed to process %s, %w", header.Name, err)
		}
	}

	if has_catalog {

		_, err = catalog.Seek(0, io.SeekStart)

		if err != nil {
			return fmt.Errorf("Failed to rewind catalog, %w", err)
		}

		err = processCatalog(ctx, catalog, tx, repo_ids)

		if err != nil {
			return fmt.Errorf("Failed to process catalog.csv, %w", err)
		}
	}

	err = tx.Commit()

	if err != nil {
		return fmt.Errorf("Failed to commit transaction, %w", err)
	}

	return nil
}

// processCatalog reads catalog CSV rows from r and adds each record ID to db, translating its repository ID
// with repo_ids. It returns an error if a repository ID is not in repo_ids.
func processCatalog(ctx context.Context, r io.Reader, db sql.Executor, repo_ids map[int64]int64) error {

	csv_r, err := csvdict.NewReader(r)

	if err != nil {
		return fmt.Errorf("Failed to create CSV reader, %w", err)
	}

	for row, err := range csv_r.Iterate() {

		if err != nil {
			return fmt.Errorf("Failed to read row, %w", err)
		}

		str_id, ok := row["id"]

		if !ok {
			return fmt.Errorf("Row is missing 'id' column")
		}

		str_repo_id, ok := row["repo_id"]

		if !ok {
			return fmt.Errorf("Row is missing 'repo_id' column")
		}

		id, err := strconv.ParseInt(str_id, 10, 64)

		if err != nil {
			return fmt.Errorf("Failed to parse %s, %w", str_id, err)
		}

		repo_id, err := strconv.ParseInt(str_repo_id, 10, 64)

		if err != nil {
			return fmt.Errorf("Failed to parse %s, %w", str_repo_id, err)
		}

		db_repo_id, ok := repo_ids[repo_id]

		if !ok {
			return fmt.Errorf("Missing lookup entry for %d", repo_id)
		}

		err = sql.AddToCatalog(ctx, db, id, db_repo_id)

		if err != nil {
			return fmt.Errorf("Failed to add row to catalog, %w", err)
		}
	}

	return nil
}

// processSources reads sources CSV rows from r, adds any repository not already in db and records in repo_ids
// the ID that db uses for each repository ID in r.
func processSources(ctx context.Context, r io.Reader, db sql.Executor, repo_ids map[int64]int64) error {

	csv_r, err := csvdict.NewReader(r)

	if err != nil {
		return fmt.Errorf("Failed to create CSV reader, %w", err)
	}

	for row, err := range csv_r.Iterate() {

		if err != nil {
			return fmt.Errorf("Failed to read row, %w", err)
		}

		str_id, ok := row["id"]

		if !ok {
			return fmt.Errorf("Row is missing 'id' column")
		}

		name, ok := row["name"]

		if !ok {
			return fmt.Errorf("Row is missing 'name' column")
		}

		id, err := strconv.ParseInt(str_id, 10, 64)

		if err != nil {
			return fmt.Errorf("Failed to parse %s, %w", str_id, err)
		}

		db_id, exists, err := sql.GetSourceID(ctx, db, name)

		if err != nil {
			return err
		}

		if !exists {

			db_id = id
			err = sql.AddToSources(ctx, db, name, id)

			if err != nil {
				return fmt.Errorf("Failed to add row to sources, %w", err)
			}
		}

		repo_ids[id] = db_id
	}

	return nil
}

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
// sources and catalog CSV files to db, in the order they appear in the archive.
func processArchiveWithReader(ctx context.Context, r io.Reader, db *gosql.DB) error {

	gzip_r, err := gzip.NewReader(r)

	if err != nil {
		return fmt.Errorf("Failed to unzip archive, %w", err)
	}

	tar_r := tar.NewReader(gzip_r)

	for {

		header, err := tar_r.Next()

		if err == io.EOF {
			break
		}

		if err != nil {
			return fmt.Errorf("..., %w", err)
		}

		// Account for 0-length CSV files (repos with no records)

		if header.Size == 0 {
			continue
		}

		switch header.Name {
		case "sources.csv":
			err = processSources(ctx, tar_r, db)
		case "catalog.csv":
			err = processCatalog(ctx, tar_r, db)
		default:
			// pass
		}

		if err != nil {
			return fmt.Errorf("Failed to process %s, %w", header.Name, err)
		}
	}

	return nil
}

// processCatalog reads catalog CSV rows from r and adds each record ID and repository ID to db.
func processCatalog(ctx context.Context, r io.Reader, db *gosql.DB) error {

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

		err = sql.AddToCatalog(ctx, db, id, repo_id)

		if err != nil {
			return fmt.Errorf("Failed to add row to sources, %w", err)
		}
	}

	return nil
}

// processSources reads sources CSV rows from r and adds each repository name and ID to db.
func processSources(ctx context.Context, r io.Reader, db *gosql.DB) error {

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

		err = sql.AddToSources(ctx, db, name, id)

		if err != nil {
			return fmt.Errorf("Failed to add row to sources, %w", err)
		}

	}

	return nil
}

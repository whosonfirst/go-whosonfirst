package producer

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/sfomuseum/go-csvdict/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid"
)

// CSVProducer is a Producer that writes catalog and sources CSV files and bundles them in a gzipped tar archive.
type CSVProducer struct {
	// Producer is the embedded interface; it is left nil and its methods are implemented by CSVProducer.
	Producer
	// archive_filename is the path of the .tar.gz file to create.
	archive_filename string
	// catalog_filename is the path of the temporary catalog CSV file.
	catalog_filename string
	// sources_filename is the path of the temporary sources CSV file.
	sources_filename string
	// catalog_writer writes to the temporary catalog CSV file.
	catalog_writer io.WriteCloser
	// sources_writer writes to the temporary sources CSV file.
	sources_writer io.WriteCloser
	// catalog_csv_wr writes rows to catalog_writer; nil until the first row.
	catalog_csv_wr *csvdict.Writer
	// sources_csv_wr writes rows to sources_writer; nil until the first row.
	sources_csv_wr *csvdict.Writer
	// path_repo is the optional property path holding the repository name; if empty wof:repo is used.
	path_repo string
	// sources records the repository names already written to the sources file.
	sources sync.Map
	// duplicates reports IDs with more than one repository.
	duplicates duplicates
}

func init() {
	ctx := context.Background()
	RegisterProducer(ctx, "csv", NewCSVProducer)
}

// NewCSVProducer returns a new CSVProducer for 'uri'. The required ?archive parameter is the path of the .tar.gz file to create
// and the optional ?path-repo parameter is a path to the property in each record holding the repository name (instead of wof:repo).
// It returns an error if ?archive is missing or the temporary CSV files can't be created.
func NewCSVProducer(ctx context.Context, uri string) (Producer, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	archive_filename := q.Get("archive")

	if archive_filename == "" {
		return nil, fmt.Errorf("Missing ?archive parameter")
	}

	path_repo := q.Get("path-repo")

	catalog_writer, err := os.CreateTemp("", "catalog")

	if err != nil {
		return nil, fmt.Errorf("Failed to create catalog writer, %w", err)
	}

	sources_writer, err := os.CreateTemp("", "sources")

	if err != nil {
		return nil, fmt.Errorf("Failed to create catalog writer, %w", err)
	}

	p := &CSVProducer{
		archive_filename: archive_filename,
		catalog_filename: catalog_writer.Name(),
		sources_filename: sources_writer.Name(),
		catalog_writer:   catalog_writer,
		sources_writer:   sources_writer,
		path_repo:        path_repo,
	}

	return p, nil
}

// PopulateWithIterator iterates 'iterator_sources' with the iterator for 'iterator_uri', skipping alternate geometry files,
// and writes ID-to-repo rows to temporary catalog and sources CSV files. Once iteration completes those files are closed and
// written to the archive named in the producer's URI. It returns an error if any record can't be read or written.
func (p *CSVProducer) PopulateWithIterator(ctx context.Context, iterator_uri string, iterator_sources ...string) error {
	return populateConsumers(ctx, iterator_uri, iterator_sources, p)
}

func (p *CSVProducer) pathRepo() string {
	return p.path_repo
}

// consume writes the rows for one record.
func (p *CSVProducer) consume(ctx context.Context, rec record) error {

	id := rec.id
	p.duplicates.add(id, rec.repo)

	repo, _, err := findingaid.GetRepo(ctx, rec.repo)

	if err != nil {
		return fmt.Errorf("Failed to retrieve repo for %s, %w", rec.path, err)
	}

	if _, written := p.sources.LoadOrStore(repo.Name, true); !written {

		row := map[string]string{
			"id":   strconv.FormatInt(repo.Id, 10),
			"name": repo.Name,
		}

		if p.sources_csv_wr == nil {

			w, err := csvdict.NewWriter(p.sources_writer)

			if err != nil {
				return fmt.Errorf("Failed to create CSV writer, %w", err)
			}

			p.sources_csv_wr = w
		}

		err = p.sources_csv_wr.WriteRow(row)

		if err != nil {
			return fmt.Errorf("Failed to write row for %d, %w", id, err)
		}

		p.sources_csv_wr.Flush()
	}

	row := map[string]string{
		"id":      strconv.FormatInt(id, 10),
		"repo_id": strconv.FormatInt(repo.Id, 10),
	}

	if p.catalog_csv_wr == nil {

		w, err := csvdict.NewWriter(p.catalog_writer)

		if err != nil {
			return fmt.Errorf("Failed to create CSV writer, %w", err)
		}

		p.catalog_csv_wr = w
	}

	err = p.catalog_csv_wr.WriteRow(row)

	if err != nil {
		return fmt.Errorf("Failed to write row for %d, %w", id, err)
	}

	p.catalog_csv_wr.Flush()
	return nil
}

// finish creates the archive, unless some records failed.
func (p *CSVProducer) finish(ctx context.Context, failed bool) error {

	if failed {
		return nil
	}

	err := p.catalog_writer.Close()

	if err != nil {
		return fmt.Errorf("Failed to close catalog writer, %w", err)
	}

	err = p.sources_writer.Close()

	if err != nil {
		return fmt.Errorf("Failed to close sources writer, %w", err)
	}

	err = p.createArchive(ctx)

	if err != nil {
		return fmt.Errorf("Failed to create archive, %w", err)
	}

	return nil
}

// Close reports the number of IDs found with more than one repository and removes the temporary catalog and sources
// CSV files. The archive is left in place.
func (p *CSVProducer) Close(ctx context.Context) error {

	p.duplicates.summarize()

	paths := []string{
		p.catalog_filename,
		p.sources_filename,
	}

	for _, p := range paths {

		err := os.Remove(p)

		if err != nil {
			return fmt.Errorf("Failed to remove %s, %w", p, err)
		}
	}

	return nil
}

// createArchive writes the temporary catalog and sources CSV files to a new gzipped tar archive at archive_filename,
// overwriting any existing file.
// Adapted from https://gist.github.com/maximilien/328c9ac19ab0a158a8df
func (p *CSVProducer) createArchive(ctx context.Context) error {

	f, err := os.OpenFile(p.archive_filename, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)

	if err != nil {
		return fmt.Errorf("Could not create archive file, %w", err)
	}

	defer f.Close()

	gzip_writer := gzip.NewWriter(f)
	tar_writer := tar.NewWriter(gzip_writer)

	to_archive := []string{
		p.catalog_filename,
		p.sources_filename,
	}

	for _, path := range to_archive {

		err := p.addFileToTarWriter(ctx, path, tar_writer)

		if err != nil {
			tar_writer.Close()
			gzip_writer.Close()
			return fmt.Errorf("Could not add file '%s', to archive, %w", path, err)
		}
	}

	if err := tar_writer.Close(); err != nil {
		gzip_writer.Close()
		return fmt.Errorf("Could not close tar writer, %w", err)
	}

	if err := gzip_writer.Close(); err != nil {
		return fmt.Errorf("Could not close gzip writer, %w", err)
	}

	return nil
}

// addFileToTarWriter appends the file at 'path' to 'tar_writer'. Files whose names start with "catalog" or "sources"
// are stored as "catalog.csv" and "sources.csv" respectively.
func (p *CSVProducer) addFileToTarWriter(ctx context.Context, path string, tar_writer *tar.Writer) error {

	f, err := os.Open(path)

	if err != nil {
		return fmt.Errorf("Could not open file '%s', %w", path, err)
	}

	defer f.Close()

	stat, err := f.Stat()

	if err != nil {
		return fmt.Errorf("Could not get stat for file '%s', %w", path, err)
	}

	fname := filepath.Base(path)

	if strings.HasPrefix(fname, "catalog") {
		fname = "catalog.csv"
	}

	if strings.HasPrefix(fname, "sources") {
		fname = "sources.csv"
	}

	header := &tar.Header{
		Name:    fname,
		Size:    stat.Size(),
		Mode:    int64(stat.Mode()),
		ModTime: stat.ModTime(),
	}

	err = tar_writer.WriteHeader(header)

	if err != nil {
		return fmt.Errorf("Could not write header for file '%s',%w", path, err)
	}

	_, err = io.Copy(tar_writer, f)

	if err != nil {
		return fmt.Errorf("Could not copy the file '%s' data to the tarball,%w", path, err)
	}

	return nil
}

package producer

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"

	"github.com/parquet-go/parquet-go"
	sfom_parquet "github.com/sfomuseum/go-parquet"
)

// maxRowsPerRowGroup limits the rows in each row group of a Parquet finding aid. The Parquet writer holds a
// whole row group in memory, so without a limit it would hold the whole file.
const maxRowsPerRowGroup int64 = 1024 * 1024

// ParquetRecord is a row in the Parquet finding aid, mapping a Who's On First ID to its repository name.
type ParquetRecord struct {
	// Id is the Who's On First ID of the record.
	Id int64 `parquet:"id,delta,zstd"`
	// Repo is the name of the repository containing the record.
	Repo string `parquet:"repo,dict,zstd"`
}

// ParquetProducer is a Producer that writes ParquetRecord rows, sorted by ID, to a Parquet file.
// Rows are held in memory until Close is called.
type ParquetProducer struct {
	// Producer is the embedded interface; it is left nil and its methods are implemented by ParquetProducer.
	Producer
	// path is the Parquet file to write, or "/dev/null".
	path string
	// records are the rows to write.
	records []ParquetRecord
	// row_group_size is the maximum number of rows in each row group of the file.
	row_group_size int64
	// duplicates reports IDs with more than one repository.
	duplicates duplicates
	// failed is true if the records are incomplete and must not be written.
	failed bool
	// closed is true once Close has been called.
	closed bool
}

func init() {
	MustRegisterProducer(context.Background(), "parquet", NewParquetProducer)
}

// NewParquetProducer returns a new ParquetProducer that writes to the path of 'uri'. An existing file is not
// changed until Close is called. It returns an error if 'uri' can't be parsed or the path can't be written to.
func NewParquetProducer(ctx context.Context, uri string) (Producer, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	path, err := filepath.Abs(u.Path)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive absolute path for %s, %w", u.Path, err)
	}

	// Replace the target of a symlink rather than the link itself
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}

	p := &ParquetProducer{
		path:           path,
		row_group_size: maxRowsPerRowGroup,
	}

	// Fail now, rather than after iterating everything, if the file can't be written
	if path != os.DevNull {

		info, err := os.Stat(path)

		if err == nil && !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%s is not a regular file", path)
		}

		tmp, err := p.createTemp()

		if err != nil {
			return nil, err
		}

		tmp.Close()
		os.Remove(tmp.Name())
	}

	return p, nil
}

// PopulateWithIterator iterates 'iterator_sources' with the iterator for 'iterator_uri', skipping alternate geometry files,
// and collects each record's ID and wof:repo to be written by Close. If it returns an error Close won't write the file.
func (p *ParquetProducer) PopulateWithIterator(ctx context.Context, iterator_uri string, iterator_sources ...string) error {
	return populateConsumers(ctx, iterator_uri, iterator_sources, p)
}

func (p *ParquetProducer) pathRepo() string {
	return ""
}

func (p *ParquetProducer) consume(ctx context.Context, rec record) error {
	p.records = append(p.records, ParquetRecord{Id: rec.id, Repo: rec.repo})
	return nil
}

// finish stops Close writing the file if any records failed.
func (p *ParquetProducer) finish(ctx context.Context, failed bool) error {

	if failed {
		p.failed = true
	}

	return nil
}

// Close sorts the records by ID and writes them to the Parquet file, replacing any existing file only if that succeeds.
// Identical rows are written once. An ID with more than one repository is reported and keeps a row for each.
func (p *ParquetProducer) Close(ctx context.Context) error {

	if p.closed {
		return nil
	}

	p.closed = true

	if p.failed {
		return fmt.Errorf("Not writing %s because populating it failed", p.path)
	}

	p.sortRecords()

	err := p.writeFile(ctx)
	p.records = nil

	return err
}

// sortRecords sorts the records by ID and repository, removes identical rows and reports conflicting ones.
func (p *ParquetProducer) sortRecords() {

	slices.SortFunc(p.records, func(a ParquetRecord, b ParquetRecord) int {
		return cmp.Or(cmp.Compare(a.Id, b.Id), cmp.Compare(a.Repo, b.Repo))
	})

	p.records = slices.Compact(p.records)

	for i := 1; i < len(p.records); i++ {

		prev := p.records[i-1]
		rec := p.records[i]

		if prev.Id == rec.Id {
			p.duplicates.conflict(rec.Id, prev.Repo, rec.Repo)
		}
	}

	p.duplicates.summarize()
}

// writeFile writes the records to a temporary file and then renames it to p.path.
func (p *ParquetProducer) writeFile(ctx context.Context) error {

	if p.path == os.DevNull {
		return nil
	}

	mode := os.FileMode(0644)

	if info, err := os.Stat(p.path); err == nil {
		mode = info.Mode().Perm()
	}

	tmp, err := p.createTemp()

	if err != nil {
		return err
	}

	// This fails harmlessly once the file has been renamed
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	err = tmp.Chmod(mode)

	if err != nil {
		return fmt.Errorf("Failed to set permissions for %s, %w", tmp.Name(), err)
	}

	wr, err := sfom_parquet.NewWriterWithIoWriteCloser[*ParquetRecord](ctx, tmp, parquet.MaxRowsPerRowGroup(p.row_group_size))

	if err != nil {
		return fmt.Errorf("Failed to create parquet writer, %w", err)
	}

	for i := range p.records {

		_, err := wr.WriteRow(&p.records[i])

		if err != nil {
			return fmt.Errorf("Failed to write row for %d, %w", p.records[i].Id, err)
		}
	}

	err = wr.Close()

	if err != nil {
		return fmt.Errorf("Failed to close parquet writer, %w", err)
	}

	err = os.Rename(tmp.Name(), p.path)

	if err != nil {
		return fmt.Errorf("Failed to rename %s to %s, %w", tmp.Name(), p.path, err)
	}

	return nil
}

// createTemp creates a temporary file in the same directory as p.path.
func (p *ParquetProducer) createTemp() (*os.File, error) {

	tmp, err := os.CreateTemp(filepath.Dir(p.path), filepath.Base(p.path)+".*.tmp")

	if err != nil {
		return nil, fmt.Errorf("Failed to create temporary file for %s, %w", p.path, err)
	}

	return tmp, nil
}

package parquet

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	sfom_parquet "github.com/sfomuseum/go-parquet"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/distribution"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	wof_writer "github.com/whosonfirst/go-writer/v3"
)

const (
	// Bytes of record data a source file buffers before writing a row group.
	default_source_budget = 128 << 20
	// Bytes of record data all the placetype files may buffer between them.
	default_placetype_budget = 512 << 20
)

// placetype_prefix starts the name of every placetype file.
const placetype_prefix = "wof-"

// placetype_custom is the placetype which does not have a placetype file.
const placetype_custom = "custom"

// re_placetype matches the placetype values which are safe to use in a filename.
var re_placetype = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

var _ distribution.Distribution = (*Distribution)(nil)

func init() {

	err := distribution.RegisterDistribution(context.Background(), "parquet", newDistributionFromURI)

	if err != nil {
		panic(err)
	}
}

// newDistributionFromURI returns a new Distribution for a URI in the form of:
//
//	parquet:///path/to/folder?database-engine={ENGINE}&database-dsn={DSN}
//
// The path must be absolute. The optional database parameters are passed to sql.Open, so the engine's driver
// must have been imported by the program. The database is used as described in NewDistribution, and is closed
// by Abort.
func newDistributionFromURI(ctx context.Context, uri string) (distribution.Distribution, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	if u.Host != "" || u.Path == "" {
		return nil, fmt.Errorf("Invalid URI, expected an absolute path (parquet:///path/to/folder)")
	}

	q := u.Query()
	engine := q.Get("database-engine")
	dsn := q.Get("database-dsn")

	if (engine == "") != (dsn == "") {
		return nil, fmt.Errorf("The database-engine and database-dsn parameters must be used together")
	}

	var db *sql.DB

	if engine != "" {

		db, err = sql.Open(engine, dsn)

		if err != nil {
			return nil, fmt.Errorf("Failed to open database, %w", err)
		}
	}

	d, err := NewDistribution(ctx, u.Path, db)

	if err != nil {

		if db != nil {
			db.Close()
		}

		return nil, err
	}

	d.db = db
	return d, nil
}

// Distribution writes Who's On First records to one Parquet file for each source, {name}.parquet, and at the
// same time to one file for each placetype, wof-{placetype}.parquet, in a single folder. A record is added to
// the placetype files for the values of both its wof:placetype and wof:placetype_alt properties, except that
// there is no file for the "custom" placetype.
//
// Given a database, an alternate geometry (a record with a src:alt_label property) which has neither property
// is added by Commit to the placetype files of the record with the same wof:id, taking its wof:placetype.
//
// Files are written with a ".tmp" suffix. A source file is renamed when its writer is closed and the placetype
// files are renamed by Commit. A Distribution is not safe for concurrent use.
type Distribution struct {
	// root is the folder where files are created.
	root string
	// placetypes are the open placetype files, keyed by placetype.
	placetypes map[string]*distributionFile
	// sources are the source files which have not been closed.
	sources map[*distributionFile]bool
	// buffered is the number of bytes buffered by all the placetype files.
	buffered int
	// source_budget and placetype_budget limit the number of buffered bytes.
	source_budget    int
	placetype_budget int
	// err is the first error writing to a file, after which the distribution can't be committed.
	err error
	// alternates matches alternate geometries to placetypes. It is nil if there is no database.
	alternates *alternates
	// db is the database opened from a URI, which the distribution has to close.
	db *sql.DB
}

// distributionFile is a single Parquet file being written.
type distributionFile struct {
	path     string
	writer   *sfom_parquet.ParquetWriter[*Record]
	buffered int
}

// NewDistribution returns a new Distribution writing to the folder 'root', which is created if necessary.
//
// 'db' is an empty SQLite database used to match alternate geometries to placetypes. It may be nil, in which
// case alternate geometries without a placetype are only written to source files. The caller is responsible for
// closing and removing it, after calling Abort. 'ctx' applies to the database transaction for as long as the
// Distribution is in use.
func NewDistribution(ctx context.Context, root string, db *sql.DB) (*Distribution, error) {

	err := os.MkdirAll(root, 0755)

	if err != nil {
		return nil, fmt.Errorf("Failed to create %s, %w", root, err)
	}

	d := &Distribution{
		root:             root,
		placetypes:       make(map[string]*distributionFile),
		sources:          make(map[*distributionFile]bool),
		source_budget:    default_source_budget,
		placetype_budget: default_placetype_budget,
	}

	if db != nil {

		a, err := newAlternates(ctx, db)

		if err != nil {
			return nil, err
		}

		d.alternates = a
	}

	return d, nil
}

// NewSourceWriter returns a go-writer.Writer which adds each GeoJSON feature written to it to the file for
// the source 'name' and to the matching placetype files. Closing it completes the source file.
func (d *Distribution) NewSourceWriter(ctx context.Context, name string) (wof_writer.Writer, error) {

	// Otherwise a source file could be overwritten by a placetype file
	if strings.HasPrefix(name, placetype_prefix) {
		return nil, fmt.Errorf("Source names can not start with '%s': %s", placetype_prefix, name)
	}

	f, err := d.create(ctx, name)

	if err != nil {
		return nil, err
	}

	d.sources[f] = true

	wr := &sourceWriter{
		distribution: d,
		file:         f,
	}

	return wr, nil
}

// Commit adds any alternate geometries waiting for a placetype and then completes the placetype files. It should
// be called once every source writer has been closed.
func (d *Distribution) Commit(ctx context.Context) error {

	if d.err != nil {
		return fmt.Errorf("Unable to commit after a failed write, %w", d.err)
	}

	if d.alternates != nil {

		err := d.addAlternates(ctx)

		if err != nil {
			// Trying again would add some of them twice
			d.err = err
			return fmt.Errorf("Failed to add alternate geometries, %w", err)
		}
	}

	for _, pt := range slices.Sorted(maps.Keys(d.placetypes)) {

		err := d.placetypes[pt].commit()

		if err != nil {
			return err
		}

		delete(d.placetypes, pt)
	}

	return nil
}

// Abort discards any unclosed source files and any placetype files which have not been committed, and ends the
// database transaction. It leaves files alone after every source writer has been closed and Commit has succeeded.
func (d *Distribution) Abort() {

	if d.alternates != nil {
		d.alternates.close()
		d.alternates = nil
	}

	if d.db != nil {

		err := d.db.Close()

		if err != nil {
			slog.Warn("Failed to close database", "error", err)
		}

		d.db = nil
	}

	for f := range d.sources {
		f.discard()
		delete(d.sources, f)
	}

	for pt, f := range d.placetypes {
		f.discard()
		delete(d.placetypes, pt)
	}
}

func (d *Distribution) create(ctx context.Context, name string) (*distributionFile, error) {

	path := filepath.Join(d.root, name+".parquet")

	pw, err := NewWriter(ctx, path+".tmp")

	if err != nil {
		return nil, fmt.Errorf("Failed to create writer for %s, %w", path, err)
	}

	// Rows are limited by size, below, rather than by number
	pw.SetBatchSize(100)

	return &distributionFile{path: path, writer: pw}, nil
}

// add writes 'rec' to 'source' and to the file for each of 'placetypes'.
func (d *Distribution) add(ctx context.Context, source *distributionFile, rec *Record, placetypes []string) error {

	size := len(rec.Geometry) + len(rec.Properties)

	err := source.write(rec, size)

	if err != nil {
		return err
	}

	if source.buffered >= d.source_budget {

		err := source.flush()

		if err != nil {
			return err
		}
	}

	return d.addPlacetypes(ctx, rec, placetypes)
}

// addAlternates writes each stored alternate geometry to the placetype files for its record.
func (d *Distribution) addAlternates(ctx context.Context) error {

	unmatched := 0

	err := d.alternates.each(ctx, func(id int64, body []byte) error {

		placetypes, primary, err := d.alternates.placetypes(ctx, id)

		if err != nil {
			return err
		}

		if len(placetypes) == 0 {
			unmatched++
			return nil
		}

		rec, err := RecordFromGeoJSONBytes(body)

		if err != nil {
			return err
		}

		if primary != "" {
			rec.Placetype = primary
		}

		return d.addPlacetypes(ctx, rec, placetypes)
	})

	if err != nil {
		return err
	}

	if unmatched > 0 {
		slog.Warn("Alternate geometries without a matching record are only in their source files", "count", unmatched)
	}

	return nil
}

// addPlacetypes writes 'rec' to the file for each of 'placetypes'.
func (d *Distribution) addPlacetypes(ctx context.Context, rec *Record, placetypes []string) error {

	size := len(rec.Geometry) + len(rec.Properties)

	for _, pt := range placetypes {

		if pt == placetype_custom {
			continue
		}

		f, exists := d.placetypes[pt]

		if !exists {

			var err error

			f, err = d.create(ctx, placetype_prefix+pt)

			if err != nil {
				return err
			}

			d.placetypes[pt] = f
		}

		err := f.write(rec, size)

		if err != nil {
			return err
		}

		d.buffered += size
	}

	// Flushing only the largest file keeps row groups as big as possible
	for d.buffered > d.placetype_budget {

		var largest *distributionFile

		for _, f := range d.placetypes {
			if largest == nil || f.buffered > largest.buffered {
				largest = f
			}
		}

		d.buffered -= largest.buffered

		err := largest.flush()

		if err != nil {
			return err
		}
	}

	return nil
}

func (f *distributionFile) write(rec *Record, size int) error {

	_, err := f.writer.WriteRow(rec)

	if err != nil {
		return fmt.Errorf("Failed to write to %s, %w", f.path, err)
	}

	f.buffered += size
	return nil
}

func (f *distributionFile) flush() error {

	err := f.writer.Flush()

	if err != nil {
		return fmt.Errorf("Failed to flush %s, %w", f.path, err)
	}

	f.buffered = 0
	return nil
}

func (f *distributionFile) commit() error {

	err := f.writer.Close()

	if err != nil {
		return fmt.Errorf("Failed to close %s, %w", f.path, err)
	}

	err = os.Rename(f.path+".tmp", f.path)

	if err != nil {
		return fmt.Errorf("Failed to rename %s, %w", f.path, err)
	}

	return nil
}

func (f *distributionFile) discard() {
	// The file is being removed so errors closing it don't matter
	f.writer.Close()
	os.Remove(f.path + ".tmp")
}

// recordPlacetypes returns the unique values of the wof:placetype and wof:placetype_alt properties in the
// GeoJSON feature 'body'. Either property may be a string or a list.
func recordPlacetypes(body []byte) ([]string, error) {

	placetypes := make([]string, 0, 1)

	for _, path := range []string{properties.PATH_WOF_PLACETYPE, properties.PATH_WOF_PLACETYPE_ALT} {

		for _, r := range gjson.GetBytes(body, path).Array() {

			pt := r.String()

			if pt == "" || slices.Contains(placetypes, pt) {
				continue
			}

			if !re_placetype.MatchString(pt) {
				return nil, fmt.Errorf("Invalid placetype '%s'", pt)
			}

			placetypes = append(placetypes, pt)
		}
	}

	return placetypes, nil
}

// sourceWriter implements go-writer.Writer for a single source in a Distribution.
type sourceWriter struct {
	distribution *Distribution
	file         *distributionFile
	closed       bool
}

// Write adds the GeoJSON feature in 'r' to the distribution. 'key' is ignored.
func (wr *sourceWriter) Write(ctx context.Context, key string, r io.ReadSeeker) (int64, error) {

	body, err := io.ReadAll(r)

	if err != nil {
		return 0, fmt.Errorf("Failed to read %s, %w", key, err)
	}

	rec, err := RecordFromGeoJSONBytes(body)

	if err != nil {
		return 0, err
	}

	placetypes, err := recordPlacetypes(body)

	if err != nil {
		return 0, err
	}

	err = wr.distribution.add(ctx, wr.file, rec, placetypes)

	if err == nil && wr.distribution.alternates != nil {

		is_alt := gjson.GetBytes(body, properties.PATH_SRC_ALT_LABEL).String() != ""

		switch {
		case !is_alt:
			err = wr.distribution.alternates.addRecord(ctx, rec.Id, rec.Placetype, placetypes)
		case len(placetypes) == 0:
			err = wr.distribution.alternates.addGeometry(ctx, rec.Id, body)
		}
	}

	if err != nil {
		// Remembered in case the caller is ignoring errors
		wr.distribution.err = errors.Join(wr.distribution.err, err)
		return 0, err
	}

	return 1, nil
}

// WriterURI returns the path of the source file; 'key' is ignored.
func (wr *sourceWriter) WriterURI(ctx context.Context, key string) string {
	return wr.file.path
}

// Flush writes any buffered rows of the source file.
func (wr *sourceWriter) Flush(ctx context.Context) error {
	return wr.file.flush()
}

// Close completes the source file. Subsequent calls do nothing.
func (wr *sourceWriter) Close(ctx context.Context) error {

	if wr.closed {
		return nil
	}

	wr.closed = true
	delete(wr.distribution.sources, wr.file)

	if wr.distribution.err != nil {
		wr.file.discard()
		return fmt.Errorf("Unable to complete %s after a failed write, %w", wr.file.path, wr.distribution.err)
	}

	return wr.file.commit()
}

// SetLogger is a no-op and returns nil.
func (wr *sourceWriter) SetLogger(ctx context.Context, logger *log.Logger) error {
	return nil
}

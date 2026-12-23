package sqlite

// Implement the whosonfirst/go-reader/v2.Reader interface.

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"strings"

	"github.com/whosonfirst/go-ioutil"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// Read implements the whosonfirst/go-reader interface so that the database itself can be used as a
// reader.Reader instance (reading features from the `geojson` table).
func (r *SQLiteSpatialDatabase) Read(ctx context.Context, str_uri string) (io.ReadSeekCloser, error) {

	id, uri_args, err := uri.ParseURI(str_uri)

	if err != nil {
		return nil, err
	}

	// Alt geometries may be indexed so be explicit about which record is wanted

	is_alt := 0
	alt_label := ""

	if uri_args.IsAlternate {

		alt_label, err = uri_args.AltGeom.String()

		if err != nil {
			return nil, err
		}

		is_alt = 1
	}

	q := fmt.Sprintf("SELECT body FROM %s WHERE id = ? AND is_alt = ? AND (is_alt = 0 OR alt_label = ?)", r.geojson_table.Name())

	row := r.db.QueryRowContext(ctx, q, id, is_alt, alt_label)

	var body string

	err = row.Scan(&body)

	if err != nil {
		return nil, err
	}

	sr := strings.NewReader(body)
	fh, err := ioutil.NewReadSeekCloser(sr)

	if err != nil {
		return nil, err
	}

	return fh, nil
}

// Exists returns a boolean value indicating whether 'str_uri` exists. Only the ID is checked; any alternate
// geometry label in 'str_uri' is ignored.
func (r *SQLiteSpatialDatabase) Exists(ctx context.Context, str_uri string) (bool, error) {

	id, _, err := uri.ParseURI(str_uri)

	if err != nil {
		return false, err
	}

	// TO DO : ALT STUFF HERE

	q := fmt.Sprintf("SELECT 1 FROM %s WHERE id = ?", r.geojson_table.Name())

	row := r.db.QueryRowContext(ctx, q, id)

	var one int

	err = row.Scan(&one)

	if err != nil {

		if err != sql.ErrNoRows {
			return false, err
		}

		return false, nil
	}

	return true, nil
}

// ReaderURI implements the whosonfirst/go-reader interface so that the database itself can be used as a
// reader.Reader instance
func (r *SQLiteSpatialDatabase) ReaderURI(ctx context.Context, str_uri string) string {
	return str_uri
}

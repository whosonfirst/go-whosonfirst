package findingaid

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-reader/v2"
	fa_reader "github.com/whosonfirst/go-whosonfirst/v5/findingaid/reader"
)

// runRead writes the record for each URI, read using the -reader-uri reader, to STDOUT.
func runRead(ctx context.Context, args []string) error {

	var reader_uri string
	var data_template string

	fs := flagset.NewFlagSet("findingaid read")
	fs.StringVar(&reader_uri, "reader-uri", "", "A valid findingaid:// (or other whosonfirst/go-reader/v2.Reader) URI.")
	fs.StringVar(&data_template, "data-template", "", fmt.Sprintf("A valid URI template to use for resolving final reader URIs. Default is %s", fa_reader.WHOSONFIRST_DATA_TEMPLATE))

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Resolve one or more URIs, using a Who's On First finding aid and read their corresponding Who's On First documents, outputting each to STDOUT.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s findingaid read [options] uri(N) uri(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if data_template != "" {

		u, err := url.Parse(reader_uri)

		if err != nil {
			return fmt.Errorf("Failed to parse reader URI, %w", err)
		}

		q := u.Query()
		q.Set("template", data_template)

		u.RawQuery = q.Encode()
		reader_uri = u.String()
	}

	r, err := reader.NewReader(ctx, reader_uri)

	if err != nil {
		return fmt.Errorf("Failed to create new reader, %w", err)
	}

	for _, path := range fs.Args() {

		err := copyRecord(ctx, os.Stdout, r, path)

		if err != nil {
			return err
		}
	}

	return nil
}

// copyRecord writes the record for 'path', read using 'r', to 'wr'.
func copyRecord(ctx context.Context, wr io.Writer, r reader.Reader, path string) error {

	fh, err := r.Read(ctx, path)

	if err != nil {
		return fmt.Errorf("Failed to read '%s', %w", path, err)
	}

	defer fh.Close()

	_, err = io.Copy(wr, fh)

	if err != nil {
		return fmt.Errorf("Failed to copy contents of '%s' to STDOUT, %w", path, err)
	}

	return nil
}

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
	wof_uri "github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// defaultReaderURI is the source of records if -reader-uri isn't set. No finding aid is needed to read from it.
const defaultReaderURI string = "https://data.whosonfirst.org"

// defaultFindingAidReaderURI replaces defaultReaderURI when -data-template is set, since that needs a finding aid.
const defaultFindingAidReaderURI string = "findingaid://reader?reader=https%3A%2F%2Fdata.whosonfirst.org&strategy=uri"

// deriveReaderURI returns the URI of the reader to create for the -reader-uri and -data-template flags.
func deriveReaderURI(reader_uri string, data_template string) (string, error) {

	if data_template == "" {
		return reader_uri, nil
	}

	if reader_uri == defaultReaderURI {
		reader_uri = defaultFindingAidReaderURI
	}

	u, err := url.Parse(reader_uri)

	if err != nil {
		return "", fmt.Errorf("Failed to parse reader URI, %w", err)
	}

	if u.Scheme != "findingaid" {
		return "", fmt.Errorf("-data-template requires a findingaid:// -reader-uri")
	}

	q := u.Query()
	q.Set("template", data_template)

	u.RawQuery = q.Encode()
	return u.String(), nil
}

// deriveReadPath returns the path to request from the reader for 'path'. defaultReaderURI only has the nested
// Who's On First paths; other readers are given 'path' unchanged.
func deriveReadPath(reader_uri string, path string) (string, error) {

	if reader_uri != defaultReaderURI {
		return path, nil
	}

	id, uri_args, err := wof_uri.ParseURI(path)

	if err != nil {
		return "", fmt.Errorf("Failed to parse '%s', %w", path, err)
	}

	return wof_uri.Id2RelPath(id, uri_args)
}

// runRead writes the record for each URI, read using the -reader-uri reader, to STDOUT.
func runRead(ctx context.Context, args []string) error {

	var reader_uri string
	var data_template string

	fs := flagset.NewFlagSet("findingaid read")
	fs.StringVar(&reader_uri, "reader-uri", defaultReaderURI, "A valid findingaid:// (or other whosonfirst/go-reader/v2.Reader) URI.")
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

	reader_uri, err = deriveReaderURI(reader_uri, data_template)

	if err != nil {
		return err
	}

	r, err := reader.NewReader(ctx, reader_uri)

	if err != nil {
		return fmt.Errorf("Failed to create new reader, %w", err)
	}

	for _, path := range fs.Args() {

		read_path, err := deriveReadPath(reader_uri, path)

		if err != nil {
			return err
		}

		err = copyRecord(ctx, os.Stdout, r, read_path)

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

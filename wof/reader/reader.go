package reader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/whosonfirst/go-ioutil"
	wof_reader "github.com/whosonfirst/go-reader/v2"
)

// READER_SCHEME is the scheme under which this package's Reader is registered.
const READER_SCHEME string = "wof-cli"

// STDIN is the URI that refers to standard input.
const STDIN string = "-"

func init() {
	ctx := context.Background()
	err := wof_reader.RegisterReader(ctx, READER_SCHEME, NewReader)

	if err != nil {
		panic(err)
	}
}

// ReadCloserFromURI returns an io.ReadCloser for 'uri', which is either STDIN or a local file path. The boolean
// result is true if the reader is os.Stdin (and so should not be closed by the caller).
func ReadCloserFromURI(ctx context.Context, uri string) (io.ReadCloser, bool, error) {

	if uri == STDIN {
		return os.Stdin, true, nil
	}

	r, err := os.Open(uri)

	if err != nil {
		return nil, false, err
	}

	return r, false, nil
}

// BytesFromURI returns the full contents of 'uri', which is either STDIN or a local file path.
func BytesFromURI(ctx context.Context, uri string) ([]byte, error) {

	r, is_stdin, err := ReadCloserFromURI(ctx, uri)

	if err != nil {
		return nil, err
	}

	if !is_stdin {
		defer r.Close()
	}

	return io.ReadAll(r)
}

// Reader implements the `whosonfirst/go-reader/v2.Reader` interface.
type Reader struct {
	// Reader is the embedded interface; it is left nil and its methods are implemented by Reader.
	wof_reader.Reader
}

// NewReader returns a new Reader; 'uri' is ignored.
func NewReader(ctx context.Context, uri string) (wof_reader.Reader, error) {

	r := &Reader{}
	return r, nil
}

// Read opens 'path' (a local file, or STDIN if 'path' is "-") and returns it as an `io.ReadSeekCloser`.
func (r *Reader) Read(ctx context.Context, path string) (io.ReadSeekCloser, error) {

	rdr, _, err := ReadCloserFromURI(ctx, path)

	if err != nil {
		return nil, err
	}

	return ioutil.NewReadSeekCloser(rdr)
}

// Exists reports whether 'path' is an existing local file. STDIN is always reported as existing.
func (r *Reader) Exists(ctx context.Context, path string) (bool, error) {

	if path == STDIN {
		return true, nil
	}

	_, err := os.Stat(path)

	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("Failed to stat %s, %w", path, err)
	}

	return true, nil
}

// ReaderURI returns the value of 'path'.
func (r *Reader) ReaderURI(ctx context.Context, path string) string {
	return path
}

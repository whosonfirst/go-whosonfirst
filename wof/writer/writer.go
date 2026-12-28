package writer

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/natefinch/atomic"
	wof_writer "github.com/whosonfirst/go-writer/v3"
)

// WRITER_SCHEME is the URI scheme under which `NewWriter` is registered with go-writer.
const WRITER_SCHEME string = "wof-cli"

// STDOUT is the URI that causes `Write` and `WriteReader` to write to standard output.
const STDOUT string = "-"

func init() {
	ctx := context.Background()
	err := wof_writer.RegisterWriter(ctx, WRITER_SCHEME, NewWriter)

	if err != nil {
		panic(err)
	}
}

// Write writes the data in 'body' to 'uri', which is either STDOUT or a local file path. Files are written atomically.
func Write(ctx context.Context, uri string, body []byte) error {

	br := bytes.NewReader(body)
	return WriteReader(ctx, uri, br)
}

// WriteReader writes the data in 'r' to 'uri', which is either STDOUT or a local file path. Files are written atomically.
func WriteReader(ctx context.Context, uri string, r io.Reader) error {

	if uri == STDOUT {

		_, err := io.Copy(os.Stdout, r)

		if err != nil {
			return fmt.Errorf("Failed to write body, %w", err)
		}

		return nil
	}

	return atomic.WriteFile(uri, r)
}

// Writer implements the `whosonfirst/go-writer/v3.Writer` interface.
type Writer struct {
	// Writer is the embedded interface; it is never assigned and all its methods are implemented by Writer.
	wof_writer.Writer
}

// NewWriter returns a `Writer` instance implementing the `whosonfirst/go-writer/v3.Writer` interface; 'uri' is ignored.
func NewWriter(ctx context.Context, uri string) (wof_writer.Writer, error) {
	wr := &Writer{}
	return wr, nil
}

// Write writes the content of 'r' to 'path' using `WriteReader`. The returned byte count is always 0.
func (wr *Writer) Write(ctx context.Context, path string, r io.ReadSeeker) (int64, error) {

	err := WriteReader(ctx, path, r)

	if err != nil {
		return 0, err
	}

	return 0, nil
}

// WriterURI returns the value of 'path'.
func (wr *Writer) WriterURI(ctx context.Context, path string) string {
	return path
}

// Flush is a no-op to conform to the `Writer` interface and returns nil.
func (wr *Writer) Flush(ctx context.Context) error {
	return nil
}

// Close is a no-op to conform to the `Writer` interface and returns nil.
func (wr *Writer) Close(ctx context.Context) error {
	return nil
}

// SetLogger is a no-op to conform to the `Writer` interface and returns nil.
func (wr *Writer) SetLogger(ctx context.Context, logger *log.Logger) error {
	return nil
}

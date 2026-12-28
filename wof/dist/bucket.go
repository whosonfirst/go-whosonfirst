package dist

import (
	"context"
	"fmt"
	"io"

	"github.com/whosonfirst/go-whosonfirst/v5/distribution"
	"gocloud.dev/blob"
)

// writeIndices writes 'list' to index.json and index.html in 'b', replacing any existing files. index.html also
// describes the fields of 'record', the type of the records in the files.
func writeIndices(ctx context.Context, b *blob.Bucket, list distribution.InfoList, record any) error {

	// index.html is written last since it links to index.json
	err := writeFile(ctx, b, "index.json", "application/json", list.AsJSON)

	if err != nil {
		return err
	}

	as_html := func(w io.Writer) error {
		return list.AsHTML(w, record)
	}

	return writeFile(ctx, b, "index.html", "text/html; charset=utf-8", as_html)
}

// writeFile creates the file 'name' in 'b' with the output of 'write'.
func writeFile(ctx context.Context, b *blob.Bucket, name string, content_type string, write func(io.Writer) error) error {

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	wr, err := b.NewWriter(ctx, name, &blob.WriterOptions{ContentType: content_type})

	if err != nil {
		return fmt.Errorf("Failed to create bucket writer for %s, %w", name, err)
	}

	err = write(wr)

	if err != nil {
		// Cancelling first means that closing the writer doesn't create the file
		cancel()
		wr.Close()
		return fmt.Errorf("Failed to write %s, %w", name, err)
	}

	err = wr.Close()

	if err != nil {
		return fmt.Errorf("Failed to close %s, %w", name, err)
	}

	return nil
}

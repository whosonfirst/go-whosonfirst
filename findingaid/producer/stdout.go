package producer

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/whosonfirst/go-whosonfirst/v5/findingaid"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// StdoutProducer is a Producer that prints "{id} {repo}" lines to STDOUT.
type StdoutProducer struct {
	// Producer is the embedded interface; it is left nil and its methods are implemented by StdoutProducer.
	Producer
}

func init() {
	MustRegisterProducer(context.Background(), "stdout", NewStdoutProducer)
}

// NewStdoutProducer returns a new StdoutProducer. 'uri' is ignored and the returned error is always nil.
func NewStdoutProducer(ctx context.Context, uri string) (Producer, error) {

	p := &StdoutProducer{}
	return p, nil
}

// PopulateWithIterator iterates 'iterator_sources' with the iterator for 'iterator_uri' and prints an "{id} {repo}" line
// for each record, skipping alternate geometry files.
func (p *StdoutProducer) PopulateWithIterator(ctx context.Context, iterator_uri string, iterator_sources ...string) error {

	iter, err := iterate.NewIterator(ctx, iterator_uri)

	if err != nil {
		return fmt.Errorf("Failed to create iterator, %w", err)
	}

	for rec, err := range iter.Iterate(ctx, iterator_sources...) {

		if err != nil {
			return err
		}

		defer rec.Body.Close()

		id, uri_args, err := uri.ParseURI(rec.Path)

		if err != nil {
			rec.Body.Close()
			return fmt.Errorf("Failed to parse %s, %w", rec.Path, err)
		}

		if uri_args.IsAlternate {
			rec.Body.Close()
			continue
		}

		// Get wof:repo

		body, err := io.ReadAll(rec.Body)

		if err != nil {
			rec.Body.Close()
			return fmt.Errorf("Failed to read %s, %w", rec.Path, err)
		}

		repo, _, err := findingaid.GetRepoWithBytes(ctx, body)

		if err != nil {
			rec.Body.Close()
			return fmt.Errorf("Failed to retrieve repo for %s, %w", rec.Path, err)
		}

		repo_name := repo.Name

		fmt.Fprintf(os.Stdout, "%d %s\n", id, repo_name)

		if err != nil {
			rec.Body.Close()
			return fmt.Errorf("Failed to store %s, %w", rec.Path, err)
		}

		rec.Body.Close()
	}

	return nil
}

// Close does nothing and returns nil.
func (p *StdoutProducer) Close(ctx context.Context) error {
	return nil
}

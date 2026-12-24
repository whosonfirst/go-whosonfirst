package producer

import (
	"context"
	"fmt"
	"os"
)

// StdoutProducer is a Producer that prints "{id} {repo}" lines to STDOUT.
type StdoutProducer struct {
	// Producer is the embedded interface; it is left nil and its methods are implemented by StdoutProducer.
	Producer
	// duplicates reports IDs with more than one repository.
	duplicates duplicates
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
	return populateConsumers(ctx, iterator_uri, iterator_sources, p)
}

func (p *StdoutProducer) pathRepo() string {
	return ""
}

// consume prints one record.
func (p *StdoutProducer) consume(ctx context.Context, rec record) error {

	p.duplicates.add(rec.id, rec.repo)

	_, err := fmt.Fprintf(os.Stdout, "%d %s\n", rec.id, rec.repo)

	if err != nil {
		return fmt.Errorf("Failed to print %s, %w", rec.path, err)
	}

	return nil
}

func (p *StdoutProducer) finish(ctx context.Context, failed bool) error {
	return nil
}

// Close reports the number of IDs found with more than one repository and returns nil.
func (p *StdoutProducer) Close(ctx context.Context) error {
	p.duplicates.summarize()
	return nil
}

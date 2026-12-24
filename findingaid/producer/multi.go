package producer

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
)

// MultiProducer is a Producer that fans out to multiple child producers.
type MultiProducer struct {
	// Producer is the embedded interface; it is left nil and its methods are implemented by MultiProducer.
	Producer
	// producers are the child producers.
	producers []Producer
}

func init() {
	ctx := context.Background()
	RegisterProducer(ctx, "multi", NewMultiProducer)
}

// NewMultiProducer returns a new MultiProducer for 'uri', creating a child producer for each ?producer parameter.
// It returns an error if there are no ?producer parameters or any child can't be created.
func NewMultiProducer(ctx context.Context, uri string) (Producer, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	producer_uris := q["producer"]
	producers_count := len(producer_uris)

	if producers_count == 0 {
		return nil, fmt.Errorf("No ?producer parameters defined")
	}

	producers := make([]Producer, producers_count)

	for idx, u := range producer_uris {

		p, err := NewProducer(ctx, u)

		if err != nil {
			return nil, fmt.Errorf("Failed to create new producer for '%s', %w", u, err)
		}

		producers[idx] = p
	}

	p := &MultiProducer{
		producers: producers,
	}

	return p, nil
}

// PopulateWithIterator iterates 'iterator_sources' once and passes each record to every child producer. Producers
// which can't be fed this way, such as ones registered by other packages, are called separately with the same
// arguments. A failing child doesn't stop the others, and all of the errors are returned once they have finished.
func (p *MultiProducer) PopulateWithIterator(ctx context.Context, iterator_uri string, iterator_sources ...string) error {

	var consumers []recordConsumer
	var tasks []func() error

	for _, child_p := range p.producers {

		if c, ok := child_p.(recordConsumer); ok {
			consumers = append(consumers, c)
			continue
		}

		tasks = append(tasks, func() error {

			err := child_p.PopulateWithIterator(ctx, iterator_uri, iterator_sources...)

			if err != nil {
				return fmt.Errorf("Failed to populate %T, %w", child_p, err)
			}

			return nil
		})
	}

	if len(consumers) > 0 {
		tasks = append(tasks, func() error {
			return populateConsumers(ctx, iterator_uri, iterator_sources, consumers...)
		})
	}

	return runAll(tasks)
}

// Close calls Close on every child producer concurrently and, once all have completed, returns all of their errors.
func (p *MultiProducer) Close(ctx context.Context) error {

	tasks := make([]func() error, len(p.producers))

	for i, child_p := range p.producers {

		tasks[i] = func() error {

			err := child_p.Close(ctx)

			if err != nil {
				return fmt.Errorf("Failed to close %T, %w", child_p, err)
			}

			return nil
		}
	}

	return runAll(tasks)
}

// runAll runs every task concurrently, waits for all of them and returns their errors joined.
func runAll(tasks []func() error) error {

	var wg sync.WaitGroup
	errs := make([]error, len(tasks))

	for i, task := range tasks {
		wg.Go(func() {
			errs[i] = task()
		})
	}

	wg.Wait()
	return errors.Join(errs...)
}

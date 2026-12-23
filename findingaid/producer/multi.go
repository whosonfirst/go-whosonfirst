package producer

import (
	"context"
	"fmt"
	"net/url"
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

// PopulateWithIterator calls PopulateWithIterator on every child producer concurrently, returning the first error
// encountered or nil once all have completed.
func (p *MultiProducer) PopulateWithIterator(ctx context.Context, iterator_uri string, iterator_sources ...string) error {

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	err_ch := make(chan error)
	done_ch := make(chan bool)

	remaining := len(p.producers)

	for _, child_p := range p.producers {

		go func(child_p Producer) {

			err := child_p.PopulateWithIterator(ctx, iterator_uri, iterator_sources...)

			if err != nil {
				err_ch <- fmt.Errorf("Failed to iterator with %T, %w", child_p, err)
			}

			done_ch <- true

		}(child_p)

	}

	for remaining > 0 {

		select {
		case <-done_ch:
			remaining -= 1
		case err := <-err_ch:
			return err
		}
	}

	return nil
}

// Close calls Close on every child producer concurrently, returning the first error encountered or nil once all have completed.
func (p *MultiProducer) Close(ctx context.Context) error {

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	err_ch := make(chan error)
	done_ch := make(chan bool)

	remaining := len(p.producers)

	for _, child_p := range p.producers {

		go func(child_p Producer) {

			err := child_p.Close(ctx)

			if err != nil {
				err_ch <- fmt.Errorf("Failed to close with %T, %w", child_p, err)
			}

			done_ch <- true

		}(child_p)

	}

	for remaining > 0 {

		select {
		case <-done_ch:
			remaining -= 1
		case err := <-err_ch:
			return err
		}
	}

	return nil
}

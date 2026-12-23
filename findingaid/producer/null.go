package producer

import (
	"context"
)

// NullProducer is a Producer that does nothing.
type NullProducer struct {
	// Producer is the embedded interface; it is left nil and its methods are implemented by NullProducer.
	Producer
}

func init() {
	MustRegisterProducer(context.Background(), "null", NewNullProducer)
}

// NewNullProducer returns a new NullProducer. 'uri' is ignored and the returned error is always nil.
func NewNullProducer(ctx context.Context, uri string) (Producer, error) {
	p := &NullProducer{}
	return p, nil
}

// PopulateWithIterator does nothing and returns nil.
func (p *NullProducer) PopulateWithIterator(ctx context.Context, iterator_uri string, iterator_sources ...string) error {
	return nil
}

// Close does nothing and returns nil.
func (p *NullProducer) Close(ctx context.Context) error {
	return nil
}

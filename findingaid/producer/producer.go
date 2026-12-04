package producer

import (
	"context"

	"github.com/aaronland/go-roster/v2"
)

// Producer provides an interfaces used to populate a finding aid where "populate" means updating a data store with information mapping a Who's On First ID to its corresponding repository name.
type Producer interface {
	// PopulateWithIterator will crawl one or more paths with a `whosonfirst/go-whosonfirst/v4/iterate.Iterator` instance and populate a finding aid with each record encountered.
	PopulateWithIterator(context.Context, string, ...string) error
	// Close releases any resources held by the producer and finalizes the finding aid where applicable.
	Close(context.Context) error
}

// registry maps URI schemes to Producer initialization functions.
var registry = roster.NewRegistry[Producer]()

// ProducerInitializationFunc is a function used to create a Producer from a URI.
type ProducerInitializationFunc = roster.Factory[Producer]

// MustRegisterProducer is like RegisterProducer but panics if registration fails.
func MustRegisterProducer(ctx context.Context, scheme string, fn ProducerInitializationFunc) {

	err := RegisterProducer(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterProducer registers 'fn' as the function used to create Producer instances for 'scheme'.
func RegisterProducer(ctx context.Context, scheme string, fn ProducerInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewProducer returns a new Producer for 'uri', using the initialization function registered for its scheme.
func NewProducer(ctx context.Context, uri string) (Producer, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered producer schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}

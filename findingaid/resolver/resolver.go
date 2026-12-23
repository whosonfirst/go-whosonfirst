package resolver

import (
	"context"

	"github.com/aaronland/go-roster/v2"
)

// Resolver defines a storage-independent interface for retrieving a repository name given an ID.
type Resolver interface {
	// GetRepo returns the repository name matching an ID.
	GetRepo(context.Context, int64) (string, error)
	// Close shuts down any underlying resolver connections or resources.
	Close() error
}

// registry maps URI schemes to Resolver initialization functions.
var registry = roster.NewRegistry[Resolver]()

// ResolverInitializationFunc is a function used to create a Resolver from a URI.
type ResolverInitializationFunc = roster.Factory[Resolver]

// MustRegisterResolver is like RegisterResolver but panics if registration fails.
func MustRegisterResolver(ctx context.Context, scheme string, fn ResolverInitializationFunc) {

	err := RegisterResolver(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterResolver registers 'fn' as the function used to create Resolver instances for 'scheme'.
func RegisterResolver(ctx context.Context, scheme string, fn ResolverInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewResolver returns a new Resolver for 'uri', using the initialization function registered for its scheme.
func NewResolver(ctx context.Context, uri string) (Resolver, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered resolver schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}

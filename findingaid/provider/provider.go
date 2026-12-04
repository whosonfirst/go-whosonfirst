package provider

import (
	"context"

	"github.com/aaronland/go-roster/v2"
)

type Provider interface {
	IteratorSources(context.Context) ([]string, error)
	IteratorSourcesWithURITemplate(context.Context, string) ([]string, error)
}

// registry maps URI schemes to Provider initialization functions.
var registry = roster.NewRegistry[Provider]()

// ProviderInitializationFunc is a function used to create a Provider from a URI.
type ProviderInitializationFunc = roster.Factory[Provider]

// MustRegisterProvider is like RegisterProvider but panics if registration fails.
func MustRegisterProvider(ctx context.Context, scheme string, fn ProviderInitializationFunc) {

	err := RegisterProvider(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterProvider registers 'fn' as the function used to create Provider instances for 'scheme'.
func RegisterProvider(ctx context.Context, scheme string, fn ProviderInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewProvider returns a new Provider for 'uri', using the initialization function registered for its scheme.
func NewProvider(ctx context.Context, uri string) (Provider, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered provider schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}

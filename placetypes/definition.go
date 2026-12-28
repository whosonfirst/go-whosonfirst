package placetypes

import (
	"context"

	"github.com/aaronland/go-roster/v2"
)

// Definition provides an interface for working with "core" and custom placetype specifications
// and for creating them using a URI-based syntax.
type Definition interface {
	// Specification returns the `WOFPlacetypeSpecification` instance associated with the definition.
	Specification() *WOFPlacetypeSpecification
	// Property returns the relative (base) property name whose values (placetypes) are associated with the definition's placetype specification.
	Property() string
	// URI returns the URI used to create the definition.
	URI() string
}

// registry maps URI schemes to Definition initialization functions.
var registry = roster.NewRegistry[Definition]()

// DefinitionInitializationFunc is a function used to create a Definition from a URI.
type DefinitionInitializationFunc = roster.Factory[Definition]

// MustRegisterDefinition is like RegisterDefinition but panics if registration fails.
func MustRegisterDefinition(ctx context.Context, scheme string, fn DefinitionInitializationFunc) {

	err := RegisterDefinition(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterDefinition registers 'fn' as the function used to create Definition instances for 'scheme'.
func RegisterDefinition(ctx context.Context, scheme string, fn DefinitionInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewDefinition returns a new Definition for 'uri', using the initialization function registered for its scheme.
func NewDefinition(ctx context.Context, uri string) (Definition, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the sorted list of registered definition schemes, each formatted as "scheme://".
func Schemes() []string {
	return registry.Schemes(context.Background())
}

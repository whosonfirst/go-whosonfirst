package placetypes

import (
	"context"
	"fmt"
)

// WHOSONFIRST_DEFINITION_SCHEME is the scheme used to register WhosOnFirstDefinition.
const WHOSONFIRST_DEFINITION_SCHEME string = "whosonfirst"

// WhosOnFirstDefinition is a `Definition` backed by the default Who's On First placetype specification.
type WhosOnFirstDefinition struct {
	// Definition is the embedded interface; it is never assigned and all its methods are implemented by WhosOnFirstDefinition.
	Definition
	// spec is the default placetype specification.
	spec *WOFPlacetypeSpecification
	// prop is the property name that holds placetype values.
	prop string
	// uri is the URI used to create the definition.
	uri string
}

func init() {
	ctx := context.Background()
	RegisterDefinition(ctx, "whosonfirst", NewWhosOnFirstDefinition)
}

// NewWhosOnFirstDefinition returns a `Definition` using the default placetype specification and the "wof:placetype"
// property. 'uri' is stored as-is. It returns an error if the default specification can not be created.
func NewWhosOnFirstDefinition(ctx context.Context, uri string) (Definition, error) {

	spec, err := DefaultWOFPlacetypeSpecification()

	if err != nil {
		return nil, fmt.Errorf("Failed to create default WOF placetype specification, %w", err)
	}

	s := &WhosOnFirstDefinition{
		spec: spec,
		prop: "wof:placetype",
		uri:  uri,
	}

	return s, nil
}

// Specification returns the placetype specification used by the definition.
func (s *WhosOnFirstDefinition) Specification() *WOFPlacetypeSpecification {
	return s.spec
}

// Property returns the property ("wof:placetype") that holds placetype values.
func (s *WhosOnFirstDefinition) Property() string {
	return s.prop
}

// URI returns the URI the definition was created with.
func (s *WhosOnFirstDefinition) URI() string {
	return s.uri
}

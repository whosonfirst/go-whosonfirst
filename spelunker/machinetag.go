package spelunker

// MachineTag defines an interface for working with machine tags.
type MachineTag interface {
	// Namespace returns the namespace for a given machine tag.
	Namespace() string
	// Predicate returns the predicate for a given machine tag.
	Predicate() string
	// Value returns the value for a given machine tag.
	Value() any
	// String returns the string representation for a machine tag (namespace:predicate=value).
	String() string
}

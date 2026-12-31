package graph

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
)

// Database is an experimental read-only index of principal records. Results
// include historical records. Treat returned records as immutable.
type Database interface {
	// GetRecord returns ErrNotFound for absent IDs and ErrConflict for ambiguous IDs.
	GetRecord(context.Context, int64) (*Record, error)
	// CountChildren counts direct parent_id claims, not hierarchy membership.
	CountChildren(context.Context, int64) (int64, error)
	// GetChildren pages the same direct children counted by CountChildren.
	GetChildren(context.Context, int64, Page) ([]*Record, error)
	// GetMembers pages records whose AncestorIDs include the requested ID.
	GetMembers(context.Context, int64, Page) ([]*Record, error)
	// GetSupersessionDeclarations includes claims made by other records, even
	// when the requested endpoint is absent. Order is by declarer, older, newer.
	GetSupersessionDeclarations(context.Context, int64) ([]SupersessionDeclaration, error)
}

// FeatureReader optionally supplies complete principal GeoJSON features.
type FeatureReader interface {
	GetFeature(context.Context, int64) ([]byte, error)
}

var (
	ErrNotFound = errors.New("Graph record not found")
	ErrConflict = errors.New("Conflicting graph records")
)

// Page selects a range in ascending numeric ID order, starting at offset zero.
type Page struct {
	Offset int64
	Limit  int
}

// Validate rejects negative offsets and unbounded requests.
func (p Page) Validate() error {

	if p.Offset < 0 || p.Limit < 1 {
		return fmt.Errorf("Invalid graph page offset %d or limit %d", p.Offset, p.Limit)
	}

	return nil
}

// SupersessionDeclaration preserves the declaring ID and chronological direction.
// A reciprocal pair yields two declarations, not one inferred relationship.
type SupersessionDeclaration struct {
	ID             int64
	SupersededID   int64
	SupersededByID int64
}

// SupersessionDeclarations returns distinct endpoint pairs declared by r,
// matching the supersedes table's key. Inspect r for the original arrays.
func (r *Record) SupersessionDeclarations() []SupersessionDeclaration {

	out := make([]SupersessionDeclaration, 0, len(r.Supersedes)+len(r.SupersededBy))

	for _, older := range r.Supersedes {
		out = append(out, SupersessionDeclaration{r.ID, older, r.ID})
	}
	for _, newer := range r.SupersededBy {
		out = append(out, SupersessionDeclaration{r.ID, r.ID, newer})
	}

	slices.SortFunc(out, func(a, b SupersessionDeclaration) int {
		return cmp.Or(cmp.Compare(a.SupersededID, b.SupersededID), cmp.Compare(a.SupersededByID, b.SupersededByID))
	})

	return slices.Compact(out)
}

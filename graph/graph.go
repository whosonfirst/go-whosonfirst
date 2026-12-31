// Package graph indexes declared relationships in a selection of Who's On First
// records. An unresolved reference does not imply that the target does not exist.
package graph

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"

	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// Older records sometimes mix numeric IDs and decimal strings in a single
// supersession array. Never coerce malformed values to zero (Earth).
var integers = json.UnmarshalFunc(func(raw []byte, dst *int64) error {

	if len(raw) == 0 {
		return fmt.Errorf("Empty integer value")
	}

	if raw[0] == '"' {
		raw = raw[1 : len(raw)-1]
	}

	n, err := strconv.ParseInt(string(raw), 10, 64)

	if err != nil {
		return err
	}

	*dst = n
	return nil
})

// Record describes one source document. Treat records as read-only after indexing.
type Record struct {
	Source       string             `json:"-"`
	Path         string             `json:"-"`
	FeatureID    *int64             `json:"-"`
	ID           int64              `json:"wof:id"`
	Name         string             `json:"wof:name"`
	Repo         string             `json:"wof:repo"`
	Placetype    string             `json:"wof:placetype"`
	ParentID     *int64             `json:"wof:parent_id"`
	Hierarchies  []map[string]int64 `json:"wof:hierarchy"`
	BelongsTo    []int64            `json:"wof:belongsto"`
	Supersedes   []int64            `json:"wof:supersedes"`
	SupersededBy []int64            `json:"wof:superseded_by"`
	Controlled   []string           `json:"wof:controlled"`
	IsCurrent    int64              `json:"mz:is_current"`
	Inception    string             `json:"edtf:inception"`
	Cessation    string             `json:"edtf:cessation"`
	Deprecated   string             `json:"edtf:deprecated"`
}

// SameDeclarations compares indexed fields, ignoring source and repository
// provenance. It does not compare geometry or other unindexed properties.
func (r Record) SameDeclarations(other Record) bool {

	r.Source, r.Path, r.Repo = "", "", ""
	other.Source, other.Path, other.Repo = "", "", ""
	return reflect.DeepEqual(r, other)
}

// Graph retains all copies of each ID, including conflicting declarations.
// Build it before sharing it with concurrent readers.
type Graph struct {
	records  map[int64][]*Record
	children map[int64][]*Record
	members  map[int64][]*Record
}

// New returns an empty graph.
func New() *Graph {
	return &Graph{
		records:  make(map[int64][]*Record),
		children: make(map[int64][]*Record),
		members:  make(map[int64][]*Record),
	}
}

// NewRecordFromProperties decodes the properties object of a principal feature.
func NewRecordFromProperties(body []byte) (*Record, error) {

	// Use an invalid default to distinguish a missing ID from Earth.
	rec := &Record{ID: -1, IsCurrent: -1}
	err := json.Unmarshal(body, rec, json.WithUnmarshalers(integers))

	if err != nil {
		return nil, fmt.Errorf("Failed to decode graph properties, %w", err)
	}
	if rec.ID < 0 {
		return nil, fmt.Errorf("Missing or negative wof:id")
	}

	return rec, nil
}

// NewRecordFromFeature decodes a principal feature without indexing it.
func NewRecordFromFeature(body []byte) (*Record, error) {

	id, err := properties.Id(body)

	if err != nil {
		return nil, fmt.Errorf("Failed to read wof:id, %w", err)
	}

	var feature struct {
		ID         *int64 `json:"id"`
		Properties Record `json:"properties"`
	}
	feature.Properties.IsCurrent = -1
	err = json.Unmarshal(body, &feature, json.WithUnmarshalers(integers))

	if err != nil {
		return nil, fmt.Errorf("Failed to decode feature, %w", err)
	}

	r := &feature.Properties
	if id < 0 || id != r.ID {
		return nil, fmt.Errorf("Invalid feature ID %d", r.ID)
	}
	r.FeatureID = feature.ID
	return r, nil
}

// Add indexes a principal feature without retaining its geometry or raw bytes.
func (g *Graph) Add(source, path string, body []byte) (*Record, error) {

	r, err := NewRecordFromFeature(body)

	if err != nil {
		return nil, fmt.Errorf("Failed to decode %s, %w", path, err)
	}

	r.Source, r.Path = source, path
	id := r.ID
	g.records[id] = append(g.records[id], r)
	if r.ParentID != nil && *r.ParentID >= 0 {
		g.children[*r.ParentID] = append(g.children[*r.ParentID], r)
	}

	for _, ancestor := range r.AncestorIDs() {
		g.members[ancestor] = append(g.members[ancestor], r)
	}

	return r, nil
}

// AncestorIDs returns the distinct nonnegative hierarchy IDs other than the
// record itself. It does not infer membership from parent_id or belongsto.
func (r *Record) AncestorIDs() []int64 {

	seen := make(map[int64]bool)

	for _, h := range r.Hierarchies {
		for _, ancestor := range h {
			if ancestor >= 0 && ancestor != r.ID {
				seen[ancestor] = true
			}
		}
	}

	return slices.Sorted(maps.Keys(seen))
}

// IDs returns the distinct loaded IDs in numeric order.
func (g *Graph) IDs() []int64 {
	return slices.Sorted(maps.Keys(g.records))
}

// Records returns every document for id in load order.
func (g *Graph) Records(id int64) []*Record {
	return slices.Clone(g.records[id])
}

// Children returns documents declaring id as their direct parent.
func (g *Graph) Children(id int64) []*Record {
	return slices.Clone(g.children[id])
}

// Members returns each document naming id in any hierarchy once, excluding
// self-references. Inspect Record.Hierarchies for the roles and combinations.
func (g *Graph) Members(id int64) []*Record {
	return slices.Clone(g.members[id])
}

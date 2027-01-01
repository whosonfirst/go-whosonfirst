package placetypes

import (
	"bytes"
	"embed"
	"encoding/json/v2"
	"fmt"
	"io"
	_ "log"
	_ "log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/dominikbraun/graph"
	"github.com/dominikbraun/graph/draw"
)

// FS contains the embedded default placetype specification.
//
//go:embed placetypes.json
var FS embed.FS

// TODO: Rename WOFPlacetypeSpecification to Specification in a release that allows breaking changes.

// WOFPlacetypeSpecification holds placetype definitions and their hierarchical relationships.
type WOFPlacetypeSpecification struct {
	// catalog maps string-encoded placetype IDs to placetypes.
	catalog map[string]WOFPlacetype
	// mu serializes writes to catalog in AppendPlacetype.
	mu *sync.RWMutex
	// relationships caches the results of relationship queries.
	relationships *sync.Map
}

// DefaultWOFPlacetypeSpecification loads the embedded placetype specification. Relationships are computed, and
// cached, the first time they are queried.
func DefaultWOFPlacetypeSpecification() (*WOFPlacetypeSpecification, error) {

	r, err := FS.Open("placetypes.json")

	if err != nil {
		return nil, fmt.Errorf("Failed to open placetypes, %w", err)
	}

	defer r.Close()

	spec, err := NewWOFPlacetypeSpecificationWithReader(r)

	if err != nil {
		return nil, fmt.Errorf("Failed to load placetypes, %w", err)
	}

	return spec, nil
}

// NewWOFPlacetypeSpecificationWithReader returns a `WOFPlacetypeSpecification` decoded from the JSON in 'r'.
func NewWOFPlacetypeSpecificationWithReader(r io.Reader) (*WOFPlacetypeSpecification, error) {

	var catalog map[string]WOFPlacetype

	err := json.UnmarshalRead(r, &catalog)

	if err != nil {
		return nil, fmt.Errorf("Failed to decode reader, %w", err)
	}

	mu := new(sync.RWMutex)

	relationships := new(sync.Map)

	spec := &WOFPlacetypeSpecification{
		catalog:       catalog,
		mu:            mu,
		relationships: relationships,
	}

	return spec, nil
}

// NewWOFPlacetypeSpecification returns a `WOFPlacetypeSpecification` decoded from the JSON in 'body'.
func NewWOFPlacetypeSpecification(body []byte) (*WOFPlacetypeSpecification, error) {

	r := bytes.NewReader(body)
	return NewWOFPlacetypeSpecificationWithReader(r)
}

// Placetypes returns "planet" followed by all its descendants with the 'common', 'optional', 'common_optional', or 'custom' roles.
func (spec *WOFPlacetypeSpecification) Placetypes() ([]*WOFPlacetype, error) {

	roles := AllRoles()
	return spec.PlacetypesForRoles(roles)
}

// PlacetypesForRoles returns "planet" (regardless of its role) followed by its descendants whose role matches
// any of those in 'roles'. It returns an error if 'spec' has no "planet" placetype.
func (spec *WOFPlacetypeSpecification) PlacetypesForRoles(roles []string) ([]*WOFPlacetype, error) {

	/*

		Note: In order for this to work as expected with external placetype specifications (non "core" placetypes
		like those in sfomuseum/sfomuseum-placetypes for example) the root-level placetype (the functional equivalent
		of "planet") needs to list as one its parent elements either: planet or any of the immediate children of the
		planet placetype. This is not ideal which is to say: That shouldn't be necessary, but today it is...
		(20230302/thisisaaronland)

	*/

	pl, err := spec.GetPlacetypeByName("planet")

	if err != nil {
		return nil, fmt.Errorf("Failed to load 'planet' placetype, %w", err)
	}

	pt_list := spec.DescendantsForRoles(pl, roles)

	pt_list = append([]*WOFPlacetype{pl}, pt_list...)
	return pt_list, nil
}

// GetPlacetypeByName returns a copy of the `WOFPlacetype` associated with 'name', or an error if there is none.
func (spec *WOFPlacetypeSpecification) GetPlacetypeByName(name string) (*WOFPlacetype, error) {

	for str_id, pt := range spec.catalog {

		if pt.Name == name {

			pt_id, err := strconv.Atoi(str_id)

			if err != nil {
				continue
			}

			pt_id64 := int64(pt_id)

			pt.Id = pt_id64
			return &pt, nil
		}
	}

	return nil, fmt.Errorf("Invalid placetype")
}

// GetPlacetypeById returns a copy of the `WOFPlacetype` associated with 'id', or an error if there is none.
func (spec *WOFPlacetypeSpecification) GetPlacetypeById(id int64) (*WOFPlacetype, error) {

	for str_id, pt := range spec.catalog {

		pt_id, err := strconv.Atoi(str_id)

		if err != nil {
			continue
		}

		pt_id64 := int64(pt_id)

		if pt_id64 == id {
			pt.Id = pt_id64
			return &pt, nil
		}
	}

	return nil, fmt.Errorf("Invalid placetype")
}

// AppendPlacetypeSpecification appends the placetypes defined in 'other_spec' to the catalog of available
// placetypes in 'spec' and then clears cached relationships. It returns an error if any ID or name is already
// registered; placetypes appended before the error remain in the catalog.
func (spec *WOFPlacetypeSpecification) AppendPlacetypeSpecification(other_spec *WOFPlacetypeSpecification) error {

	for _, pt := range other_spec.Catalog() {

		err := spec.AppendPlacetype(pt)

		if err != nil {
			return fmt.Errorf("Failed to append placetype %v, %w", pt, err)
		}
	}

	// Cached relationships no longer account for the new placetypes
	spec.relationships.Clear()

	return nil
}

// AppendPlacetype appends 'pt' to the catalog of available placetypes. It returns an error if the ID or name
// of 'pt' is already registered. Cached relationships are not cleared.
func (spec *WOFPlacetypeSpecification) AppendPlacetype(pt WOFPlacetype) error {

	spec.mu.Lock()
	defer spec.mu.Unlock()

	existing_pt, _ := spec.GetPlacetypeById(pt.Id)

	if existing_pt != nil {
		return fmt.Errorf("Placetype ID %d (%s) already registered", pt.Id, pt.Name)
	}

	existing_pt, _ = spec.GetPlacetypeByName(pt.Name)

	if existing_pt != nil {
		return fmt.Errorf("Placetype name '%s' (%d) already registered", pt.Name, pt.Id)
	}

	/*

		We used to do this but it makes merging external specifications problematic and I
		no longer even remember why it seemed necessary in the first place...
		(20230302/thisisaaronland)

		for _, pid := range pt.Parent {

			_, err := spec.GetPlacetypeById(pid)

			if err != nil {
				return fmt.Errorf("Failed to get placetype by ID %d, %w", pid, err)
			}
		}
	*/

	str_id := strconv.FormatInt(pt.Id, 10)
	spec.catalog[str_id] = pt
	return nil
}

// Catalog returns the catalog of placetypes contained by 'spec'.
func (spec *WOFPlacetypeSpecification) Catalog() map[string]WOFPlacetype {
	return spec.catalog
}

// IsValidPlacetype returns a boolean value indicating whether 'name' is a known and valid placetype name.
func (spec *WOFPlacetypeSpecification) IsValidPlacetype(name string) bool {

	for _, pt := range spec.catalog {

		if pt.Name == name {
			return true
		}
	}

	return false
}

// IsValidPlacetypeId returns a boolean value indicating whether 'id' is a known and valid placetype ID.
func (spec *WOFPlacetypeSpecification) IsValidPlacetypeId(id int64) bool {

	for str_id, _ := range spec.catalog {

		pt_id, err := strconv.Atoi(str_id)

		if err != nil {
			continue
		}

		pt_id64 := int64(pt_id)

		if pt_id64 == id {
			return true
		}
	}

	return false
}

// GetConcordance returns the value declared by pt for namespace and whether it is present.
func (spec *WOFPlacetypeSpecification) GetConcordance(pt *WOFPlacetype, namespace string) (string, bool) {

	value, ok := pt.Concordances[namespace]
	return value, ok
}

// GetConcordantPlacetype resolves a concordance as a placetype name in spec.
// It returns an error if the mapping is absent or the target is unknown.
func (spec *WOFPlacetypeSpecification) GetConcordantPlacetype(pt *WOFPlacetype, namespace string) (*WOFPlacetype, error) {

	name, ok := spec.GetConcordance(pt, namespace)

	if !ok {
		return nil, fmt.Errorf("Placetype %q has no concordance for %q", pt.Name, namespace)
	}

	target, err := spec.GetPlacetypeByName(name)

	if err != nil {
		return nil, fmt.Errorf("Failed to resolve %q concordance %q for %q, %w", namespace, name, pt.Name, err)
	}

	return target, nil
}

// IsAncestorWithConcordances tests literal ancestry first, then substitutes the
// named concordance on either or both endpoints. Unresolved mappings are skipped.
// Concordances are not followed recursively and do not add edges to the hierarchy.
func (spec *WOFPlacetypeSpecification) IsAncestorWithConcordances(child, parent *WOFPlacetype, namespace string) bool {

	if spec.IsAncestor(child, parent) {
		return true
	}

	mapped_parent, parent_err := spec.GetConcordantPlacetype(parent, namespace)

	if parent_err == nil && spec.IsAncestor(child, mapped_parent) {
		return true
	}

	mapped_child, child_err := spec.GetConcordantPlacetype(child, namespace)

	if child_err != nil {
		return false
	}

	if spec.IsAncestor(mapped_child, parent) {
		return true
	}

	if parent_err != nil {
		return false
	}

	return spec.IsAncestor(mapped_child, mapped_parent)
}

// IsAncestor reports whether b is an ancestor of a.
func (spec *WOFPlacetypeSpecification) IsAncestor(a *WOFPlacetype, b *WOFPlacetype) bool {

	roles := AllRoles()

	str_roles := strings.Join(roles, "-")
	key := fmt.Sprintf("%d_%d_%s_is_ancestor", a.Id, b.Id, str_roles)

	v, ok := spec.relationships.Load(key)

	if ok {
		return v.(bool)
	}

	is_ancestor := false

	for _, ancestor := range spec.AncestorsForRoles(a, roles) {

		if ancestor.Name == b.Name {
			is_ancestor = true
			break
		}
	}

	spec.relationships.Store(key, is_ancestor)
	return is_ancestor
}

// IsDescendant reports whether b is a descendant of a.
func (spec *WOFPlacetypeSpecification) IsDescendant(a *WOFPlacetype, b *WOFPlacetype) bool {

	roles := AllRoles()

	str_roles := strings.Join(roles, "-")
	key := fmt.Sprintf("%d_%d_%s_is_descendant", a.Id, b.Id, str_roles)

	v, ok := spec.relationships.Load(key)

	if ok {
		return v.(bool)
	}

	is_descendant := false

	for _, descendant := range spec.DescendantsForRoles(a, roles) {

		if descendant.Name == b.Name {
			is_descendant = true
			break
		}
	}

	spec.relationships.Store(key, is_descendant)
	return is_descendant
}

// Children returns the immediate child placetypes of 'pt', of any role. Children which are also descended
// from one of their siblings are ordered after those that are not, and are otherwise ordered by name.
func (spec *WOFPlacetypeSpecification) Children(pt *WOFPlacetype) []*WOFPlacetype {

	key := fmt.Sprintf("%d_children", pt.Id)

	v, ok := spec.relationships.Load(key)

	if ok {
		return v.([]*WOFPlacetype)
	}

	children := make([]*WOFPlacetype, 0)

	for _, details := range spec.catalog {

		for _, pid := range details.Parent {

			if pid == pt.Id {
				child_pt, _ := spec.GetPlacetypeByName(details.Name)
				children = append(children, child_pt)
			}
		}
	}

	// The catalog is a map so sort the children to give them a stable order, which sortChildren preserves
	slices.SortFunc(children, func(a *WOFPlacetype, b *WOFPlacetype) int {
		return strings.Compare(a.Name, b.Name)
	})

	sorted := sortChildren(pt, children)

	spec.relationships.Store(key, sorted)
	return sorted
}

// Ancestors returns the ancestors of role "common" for 'pt'.
func (spec *WOFPlacetypeSpecification) Ancestors(pt *WOFPlacetype) []*WOFPlacetype {
	return spec.AncestorsForRoles(pt, []string{COMMON_ROLE})
}

// AncestorsForRoles returns the ancestors matching any role in 'roles' for 'pt', including those only
// reachable through a parent whose role is not in 'roles'.
func (spec *WOFPlacetypeSpecification) AncestorsForRoles(pt *WOFPlacetype, roles []string) []*WOFPlacetype {

	str_roles := strings.Join(roles, "-")
	key := fmt.Sprintf("%d_ancestors_%s", pt.Id, str_roles)

	v, ok := spec.relationships.Load(key)

	if ok {
		return v.([]*WOFPlacetype)
	}

	// Walk the whole tree before filtering by role so that nothing is pruned along the way
	ancestors := spec.fetchAncestors(pt, make([]*WOFPlacetype, 0))

	ancestors = slices.DeleteFunc(ancestors, func(p *WOFPlacetype) bool {
		return !slices.Contains(roles, p.Role)
	})

	spec.relationships.Store(key, ancestors)
	return ancestors
}

// Parents returns the direct parents of 'pt' of role "common", in the specification's order of preference.
func (spec *WOFPlacetypeSpecification) Parents(pt *WOFPlacetype) []*WOFPlacetype {
	return spec.ParentsForRoles(pt, []string{COMMON_ROLE})
}

// ParentsForRoles returns the direct parents of 'pt' (one step up, not the full ancestry) matching any role in 'roles'.
// Order follows the `Parent` property of 'pt', which is a preference order (for example a neighbourhood's
// parents are macrohood, borough, locality). Parent IDs that are not in the specification are skipped.
func (spec *WOFPlacetypeSpecification) ParentsForRoles(pt *WOFPlacetype, roles []string) []*WOFPlacetype {

	key := fmt.Sprintf("%d_parents_%s", pt.Id, strings.Join(roles, "-"))

	v, ok := spec.relationships.Load(key)

	if ok {
		return v.([]*WOFPlacetype)
	}

	parents := make([]*WOFPlacetype, 0)

	for _, id := range pt.Parent {

		parent, err := spec.GetPlacetypeById(id)

		if err != nil || parent == nil {
			continue
		}

		if !slices.Contains(roles, parent.Role) {
			continue
		}

		parents = append(parents, parent)
	}

	spec.relationships.Store(key, parents)
	return parents
}

// Descendants returns the descendants of role "common" for 'pt'.
func (spec *WOFPlacetypeSpecification) Descendants(pt *WOFPlacetype) []*WOFPlacetype {
	return spec.DescendantsForRoles(pt, []string{COMMON_ROLE})
}

// DescendantsForRoles returns the descendants matching any role in 'roles' for 'pt', including those only
// reachable through a placetype whose role is not in 'roles'.
func (spec *WOFPlacetypeSpecification) DescendantsForRoles(pt *WOFPlacetype, roles []string) []*WOFPlacetype {

	str_roles := strings.Join(roles, "-")
	key := fmt.Sprintf("%d_descendants_%s", pt.Id, str_roles)

	v, ok := spec.relationships.Load(key)

	if ok {
		return v.([]*WOFPlacetype)
	}

	// Walk the whole tree before filtering by role so that nothing is pruned along the way
	descendants := spec.fetchDescendants(pt, make([]*WOFPlacetype, 0))

	descendants = slices.DeleteFunc(descendants, func(p *WOFPlacetype) bool {
		return !slices.Contains(roles, p.Role)
	})

	spec.relationships.Store(key, descendants)
	return descendants
}

// PlacetypesToGraphviz will generate a DOT description for 'spec' and write it to 'wr'.
func (spec *WOFPlacetypeSpecification) PlacetypesToGraphviz(wr io.Writer) error {

	gr, err := spec.GraphPlacetypes()

	if err != nil {
		return fmt.Errorf("Failed to graph placetypes, %w", err)
	}

	// https://github.com/dominikbraun/graph#visualize-a-graph-using-graphviz

	err = draw.DOT(gr, wr)

	if err != nil {
		return fmt.Errorf("Failed to generate graphviz, %w", err)
	}

	return nil
}

// GraphPlacetypes will generate a directed graph for all the placetypes defined in 'spec'.
func (spec *WOFPlacetypeSpecification) GraphPlacetypes() (graph.Graph[string, *WOFPlacetype], error) {

	// https://github.com/dominikbraun/graph#custom-types

	placetypeHash := func(pt *WOFPlacetype) string {
		return pt.Name
	}

	gr := graph.New(placetypeHash, graph.Directed(), graph.Acyclic(), graph.PreventCycles())

	lookup := new(sync.Map)

	for str_id, pt := range spec.catalog {

		color := "black"
		shape := "box"

		switch pt.Role {
		case COMMON_ROLE:
			color = COMMON_COLOUR
		case COMMON_OPTIONAL_ROLE:
			color = COMMON_OPTIONAL_COLOUR
		case OPTIONAL_ROLE:
			color = OPTIONAL_COLOUR
		case CUSTOM_ROLE:
			color = CUSTOM_COLOUR
		}

		if !pt.IsCorePlacetype() {
			shape = "ellipse"
		}

		// https://graphviz.org/doc/info/attrs.html

		attrs := []func(*graph.VertexProperties){
			graph.VertexAttribute("shape", shape),
			graph.VertexAttribute("color", color),
			graph.VertexAttribute("decorate", "true"),
			graph.VertexAttribute("margin", ".2"),
		}

		err := gr.AddVertex(&pt, attrs...)

		if err != nil {
			return nil, fmt.Errorf("Failed to add vertex for %v, %w", pt, err)
		}

		p_id := pt.Id

		// To account for the old specification files generated by the
		// py-mapzen-whosonfirst-placetypes library

		if p_id == 0 {

			p_id, err = strconv.ParseInt(str_id, 10, 64)

			if err != nil {
				return nil, fmt.Errorf("Failed to parse string ID for %v (%s), %w", pt, str_id, err)
			}
		}

		lookup.Store(p_id, pt)
	}

	for _, pt := range spec.catalog {

		for _, p_id := range pt.Parent {

			v, exists := lookup.Load(p_id)

			if !exists {
				return nil, fmt.Errorf("Failed to load parent ID (%d) for %v", p_id, pt)
			}

			p_pt := v.(WOFPlacetype)

			err := gr.AddEdge(p_pt.Name, pt.Name)

			if err != nil {
				return nil, fmt.Errorf("Failed to add edge between %v and %v, %w", p_pt, pt, err)
			}

			/*

				 TO DO: draw concordances for a given placeptye. This is block on the absence of any
				 concordance related properties on the WOFPlacetype struct.For example, sfomuseum-placetypes/placetypes/airport.json:

				{
				    "sfomuseum:role": "custom",
				    "sfomuseum:name": "airport",
				    "sfomuseum:label": "Airport",
				    "sfomuseum:parent": [ "locality", "localadmin" ],
				    "sfomuseum:concordances": {
				        "wof:placetype": "campus"
				    },
				    "sfomuseum:id": 1175747225
				}

			*/
		}

	}

	return gr, nil
}

// fetchDescendants appends to 'descendants' the descendants of 'pt', of any role, skipping duplicates, and
// returns the result. It descends two levels at a time.
func (spec *WOFPlacetypeSpecification) fetchDescendants(pt *WOFPlacetype, descendants []*WOFPlacetype) []*WOFPlacetype {

	grandkids := make([]*WOFPlacetype, 0)

	for _, kid := range spec.Children(pt) {

		descendants = spec.appendPlacetype(kid, descendants)

		for _, grandkid := range spec.Children(kid) {
			grandkids = spec.appendPlacetype(grandkid, grandkids)
		}
	}

	// Add all the grandchildren before descending into any of them, otherwise one of them may
	// end up listed after the entire subtree of its siblings
	for _, k := range grandkids {
		descendants = spec.appendPlacetype(k, descendants)
	}

	for _, k := range grandkids {
		descendants = spec.fetchDescendants(k, descendants)
	}

	return descendants
}

// fetchAncestors recursively adds to 'ancestors' the ancestors of 'pt', of any role, skipping duplicates, and
// returns the result.
func (spec *WOFPlacetypeSpecification) fetchAncestors(pt *WOFPlacetype, ancestors []*WOFPlacetype) []*WOFPlacetype {

	for _, id := range pt.Parent {

		parent, err := spec.GetPlacetypeById(id)

		if err != nil {
			continue
		}

		append_ok := true

		for _, a := range ancestors {

			if a.Id == parent.Id {
				append_ok = false
				break
			}
		}

		if append_ok {

			has_grandparent := false
			offset := -1

			for _, gpid := range parent.Parent {

				for idx, a := range ancestors {

					if a.Id == gpid {
						offset = idx
						has_grandparent = true
						break
					}
				}

				if has_grandparent {
					break
				}
			}

			// log.Printf("APPEND %s < %s GP: %t (%d)\n", parent.Name, pt.Name, has_grandparent, offset)

			if has_grandparent {

				// log.Println("WTF 1", len(ancestors))

				tail := ancestors[offset+1:]
				ancestors = ancestors[0:offset]

				ancestors = append(ancestors, parent)

				for _, a := range tail {
					ancestors = append(ancestors, a)
				}

			} else {
				ancestors = append(ancestors, parent)
			}
		}

		ancestors = spec.fetchAncestors(parent, ancestors)
	}

	return ancestors
}

// appendPlacetype appends 'pt' to 'others' if no element of 'others' has the same ID.
func (spec *WOFPlacetypeSpecification) appendPlacetype(pt *WOFPlacetype, others []*WOFPlacetype) []*WOFPlacetype {

	for _, o := range others {

		if pt.Id == o.Id {
			return others
		}
	}

	return append(others, pt)
}

// sortChildren orders 'all' so that placetypes with no parent in 'all' come first, followed by the remainder
// sorted the same way. The 'pt' argument is not used other than being passed to recursive calls.
func sortChildren(pt *WOFPlacetype, all []*WOFPlacetype) []*WOFPlacetype {

	kids := make([]*WOFPlacetype, 0)
	grandkids := make([]*WOFPlacetype, 0)

	for _, other := range all {

		is_grandkid := false

		for _, pid := range other.Parent {

			for _, p := range all {

				if pid == p.Id {
					is_grandkid = true
					break
				}
			}

			if is_grandkid {
				break
			}
		}

		if is_grandkid {
			grandkids = append(grandkids, other)
		} else {
			kids = append(kids, other)
		}
	}

	if len(grandkids) > 0 {
		grandkids = sortChildren(pt, grandkids)
	}

	for _, k := range grandkids {
		kids = append(kids, k)
	}

	return kids
}

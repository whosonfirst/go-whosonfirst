package placetypes

import (
	"slices"
	"strings"
	"testing"

	"github.com/dominikbraun/graph"
)

func TestGraphPlacetypes(t *testing.T) {

	spec, err := DefaultWOFPlacetypeSpecification()

	if err != nil {
		t.Fatalf("Failed to load default WOF placetype specification, %v", err)
	}

	gr, err := spec.GraphPlacetypes()

	if err != nil {
		t.Fatalf("Failed to graph placetypes, %v", err)
	}

	_, err = graph.TopologicalSort(gr)

	if err != nil {
		t.Fatalf("Failed to sort placetypes graph, %v", err)
	}
}

func TestChildrenOrder(t *testing.T) {

	// "alpha" is also a child of "delta" so it is ordered after its siblings despite its name
	body := []byte(`{
		"1":{"id":1,"name":"planet","role":"common","parent":[]},
		"2":{"id":2,"name":"echo","role":"common","parent":[1]},
		"3":{"id":3,"name":"delta","role":"common","parent":[1]},
		"4":{"id":4,"name":"charlie","role":"common","parent":[1]},
		"5":{"id":5,"name":"bravo","role":"common","parent":[1]},
		"6":{"id":6,"name":"alpha","role":"common","parent":[1,3]}
	}`)

	expected := []string{"bravo", "charlie", "delta", "echo", "alpha"}

	// Map iteration order is random and results are cached so check a number of new specifications
	for range 20 {

		spec, err := NewWOFPlacetypeSpecification(body)

		if err != nil {
			t.Fatalf("Failed to create specification, %v", err)
		}

		planet, err := spec.GetPlacetypeByName("planet")

		if err != nil {
			t.Fatalf("Failed to get placetype, %v", err)
		}

		names := make([]string, 0)

		for _, pt := range spec.Children(planet) {
			names = append(names, pt.Name)
		}

		if !slices.Equal(names, expected) {
			t.Fatalf("Unexpected order, got %v want %v", names, expected)
		}
	}
}

func TestAncestorsUnknownParent(t *testing.T) {

	spec, err := NewWOFPlacetypeSpecification([]byte(`{"1":{"id":1,"name":"planet","role":"common","parent":[]},"2":{"id":2,"name":"test","role":"common","parent":[999,1]}}`))

	if err != nil {
		t.Fatalf("Failed to create specification, %v", err)
	}

	pt, err := spec.GetPlacetypeByName("test")

	if err != nil {
		t.Fatalf("Failed to get placetype, %v", err)
	}

	ancestors := spec.AncestorsForRoles(pt, []string{"common"})

	if len(ancestors) != 1 || ancestors[0].Name != "planet" {
		t.Fatalf("Unexpected ancestors, %v", ancestors)
	}
}

func TestParentsForRoles(t *testing.T) {

	spec, err := DefaultWOFPlacetypeSpecification()

	if err != nil {
		t.Fatalf("Failed to load default WOF placetype specification, %v", err)
	}

	names := func(pts []*WOFPlacetype) []string {
		n := make([]string, len(pts))
		for i, pt := range pts {
			n[i] = pt.Name
		}
		return n
	}

	tests := []struct {
		placetype string
		roles     []string
		expected  []string
	}{
		{"neighbourhood", []string{"common"}, []string{"locality"}},
		{"neighbourhood", []string{"common", "common_optional"}, []string{"borough", "locality"}},
		{"neighbourhood", []string{"common", "common_optional", "optional"}, []string{"macrohood", "borough", "locality"}},
		{"planet", []string{"common", "common_optional", "optional"}, []string{}},
	}

	for _, test := range tests {

		pt, err := spec.GetPlacetypeByName(test.placetype)

		if err != nil {
			t.Fatalf("Failed to get placetype %s, %v", test.placetype, err)
		}

		got := names(spec.ParentsForRoles(pt, test.roles))

		if strings.Join(got, ",") != strings.Join(test.expected, ",") {
			t.Fatalf("Unexpected parents for %s %v: %v (expected %v)", test.placetype, test.roles, got, test.expected)
		}
	}

	// A parent ID missing from the specification must be skipped, not panic.
	orphan := &WOFPlacetype{Id: 1, Name: "orphan", Role: "common", Parent: []int64{-999}}

	if len(spec.ParentsForRoles(orphan, []string{"common"})) != 0 {
		t.Fatalf("Expected no parents for orphan")
	}
}

func TestAncestorWithConcordances(t *testing.T) {

	body := []byte(`{
		"1":{"id":1,"name":"airport","role":"custom","parent":[],"concordances":{"wof:placetype":"campus","other:type":"unknown"}},
		"2":{"id":2,"name":"hangar","role":"custom","parent":[],"concordances":{"wof:placetype":"building"}},
		"3":{"id":3,"name":"airfield","role":"custom","parent":[],"concordances":{"wof:placetype":"airport"}}
	}`)

	custom, err := NewWOFPlacetypeSpecification(body)

	if err != nil {
		t.Fatal(err)
	}

	airport, err := custom.GetPlacetypeById(1)

	if err != nil {
		t.Fatal(err)
	}

	namespace := "wof:placetype"
	_, err = custom.GetConcordantPlacetype(airport, namespace)

	if err == nil {
		t.Fatal("Expected an error before campus is registered")
	}

	spec, err := DefaultWOFPlacetypeSpecification()

	if err != nil {
		t.Fatal(err)
	}

	err = spec.AppendPlacetypeSpecification(custom)

	if err != nil {
		t.Fatal(err)
	}

	campus, err := spec.GetConcordantPlacetype(airport, namespace)

	if err != nil {
		t.Fatal(err)
	}

	if campus.Name != "campus" {
		t.Fatalf("Unexpected concordant placetype %q", campus.Name)
	}

	tests := []struct {
		child, parent, namespace string
		expected                 bool
	}{
		{"building", "airport", namespace, true},
		{"hangar", "campus", namespace, true},
		{"hangar", "airport", namespace, true},
		{"building", "campus", "missing", true},
		{"building", "airport", "other:type", false},
		{"building", "airfield", namespace, false},
		{"airport", "hangar", namespace, false},
	}

	for _, test := range tests {

		child, err := spec.GetPlacetypeByName(test.child)

		if err != nil {
			t.Fatal(err)
		}

		parent, err := spec.GetPlacetypeByName(test.parent)

		if err != nil {
			t.Fatal(err)
		}

		got := spec.IsAncestorWithConcordances(child, parent, test.namespace)

		if got != test.expected {
			t.Errorf("Child %s, parent %s, namespace %s: got %t, want %t", child, parent, test.namespace, got, test.expected)
		}
	}

	building, err := spec.GetPlacetypeByName("building")

	if err != nil {
		t.Fatal(err)
	}

	if spec.IsAncestor(building, airport) {
		t.Fatal("Concordance lookup changed literal ancestry")
	}
}

func TestAppendSpecification(t *testing.T) {

	spec, err := DefaultWOFPlacetypeSpecification()

	if err != nil {
		t.Fatalf("Failed to load default WOF placetype specification, %v", err)
	}

	parents := []int64{
		102312307, // country
	}

	pt := WOFPlacetype{
		Id:     1,
		Name:   "map",
		Role:   "optional",
		Parent: parents,
	}

	err = spec.AppendPlacetype(pt)

	if err != nil {
		t.Fatalf("Failed to append placetype, %v", err)
	}

	_, err = spec.GetPlacetypeById(pt.Id)

	if err != nil {
		t.Fatalf("Failed to get placetype by ID, %v", err)
	}

	_, err = spec.GetPlacetypeByName(pt.Name)

	if err != nil {
		t.Fatalf("Failed to get placetype by name, %v", err)
	}

}

package placetypes

import (
	"testing"
)

func TestIsValidPlacetype(t *testing.T) {

	is_valid := []string{
		"custom",
		"postalregion",
		"locality",
		"microhood",
	}

	not_valid := []string{
		"airport",
		"hamlet",
		"village",
	}

	for _, n := range is_valid {

		if !IsValidPlacetype(n) {
			t.Fatalf("Expected '%s' to be valid placetype", n)
		}
	}

	for _, n := range not_valid {

		if IsValidPlacetype(n) {
			t.Fatalf("Did no expect '%s' to be valid placetype", n)
		}
	}

}

func TestIsCorePlacetype(t *testing.T) {

	is_core := []string{
		"region",
		"disputed",
		"localadmin",
		"postalregion",
		"custom",
	}

	not_core := []string{
		"airport",
		"gate",
	}

	for _, n := range is_core {

		if !isCorePlacetype(n) {
			t.Fatalf("Expected '%s' to be core placetype", n)
		}
	}

	for _, n := range not_core {

		if isCorePlacetype(n) {
			t.Fatalf("'%s' not expected to be core placetype", n)
		}
	}

}

func TestIsAncestor(t *testing.T) {

	a, err := GetPlacetypeByName("locality")

	if err != nil {
		t.Fatalf("Failed to get locality placetype, %v", err)
	}

	b, err := GetPlacetypeByName("country")

	if err != nil {
		t.Fatalf("Failed to get country placetype, %v", err)
	}

	if !IsAncestor(a, b) {
		t.Fatalf("Expected b to be ancestor of a")
	}
}

func TestPlacetypesOrder(t *testing.T) {

	all, err := Placetypes()

	if err != nil {
		t.Fatalf("Failed to get placetypes, %v", err)
	}

	offsets := make(map[string]int)

	for i, pt := range all {
		offsets[pt.Name] = i
	}

	country, err := GetPlacetypeByName("country")

	if err != nil {
		t.Fatalf("Failed to get country placetype, %v", err)
	}

	// Children of country should not be listed after the subtrees of their siblings
	for _, pt := range Children(country) {

		if offsets[pt.Name] > offsets["county"] {
			t.Fatalf("Expected %s to be listed before county", pt.Name)
		}
	}
}

func TestDescendantsForRolesNotPruned(t *testing.T) {

	pt, err := GetPlacetypeByName("macrocounty")

	if err != nil {
		t.Fatalf("Failed to get macrocounty placetype, %v", err)
	}

	// Optional descendants of macrocounty are only reachable through placetypes with other roles
	if len(DescendantsForRoles(pt, []string{OPTIONAL_ROLE})) == 0 {
		t.Fatalf("Expected macrocounty to have optional descendants")
	}
}

func TestAncestorsForRolesNotPruned(t *testing.T) {

	pt, err := GetPlacetypeByName("wing")

	if err != nil {
		t.Fatalf("Failed to get wing placetype, %v", err)
	}

	// Common ancestors of wing are only reachable through placetypes with other roles
	if len(AncestorsForRoles(pt, []string{COMMON_ROLE})) == 0 {
		t.Fatalf("Expected wing to have common ancestors")
	}
}

func TestIsDescendant(t *testing.T) {

	a, err := GetPlacetypeByName("country")

	if err != nil {
		t.Fatalf("Failed to get country placetype, %v", err)
	}

	b, err := GetPlacetypeByName("microhood")

	if err != nil {
		t.Fatalf("Failed to get microhood placetype, %v", err)
	}

	if !IsDescendant(a, b) {
		t.Fatalf("Expected b to be descendant of a")
	}
}

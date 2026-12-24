package hierarchies

import (
	"slices"
	"testing"
)

func TestAncestorIdsForLabel(t *testing.T) {

	full := map[string]int64{
		"continent_id":     1,
		"country_id":       2,
		"region_id":        3,
		"county_id":        4,
		"localadmin_id":    5,
		"locality_id":      6,
		"neighbourhood_id": 7,
		"campus_id":        8,
		"building_id":      9,
		"wing_id":          10,
		"concourse_id":     11,
		"arcade_id":        12,
	}

	tests := []struct {
		placetype string
		expected  []int64
	}{
		{"continent", []int64{}},
		{"empire", []int64{}},
		{"country", []int64{}},
		{"region", []int64{2}},
		{"marinearea", []int64{2}},
		{"county", []int64{3, 2}},
		{"locality", []int64{3, 2}},
		{"neighbourhood", []int64{5, 6, 3, 2}},
		{"venue", []int64{7, 5, 6, 3, 2}},
		{"building", []int64{8, 6, 3, 2}},
		{"wing", []int64{9, 8, 6, 2}},
		{"concourse", []int64{10, 9, 8, 6, 2}},
		{"arcade", []int64{11, 10, 9, 8, 2}},
		{"enclosure", []int64{12, 11, 10, 8, 2}},
		{"unknown", []int64{}},
	}

	for _, tt := range tests {

		t.Run(tt.placetype, func(t *testing.T) {

			ids := AncestorIdsForLabel(&AncestorIdsForLabelOptions{
				Hierarchies: []map[string]int64{full},
				Placetype:   tt.placetype,
			})

			if !slices.Equal(ids, tt.expected) {
				t.Fatalf("Expected %v but got %v", tt.expected, ids)
			}
		})
	}
}

func TestAncestorIdsForLabelMultipleHierarchies(t *testing.T) {

	a := map[string]int64{"country_id": 1, "region_id": 2, "locality_id": 10}
	b := map[string]int64{"country_id": 1, "region_id": 2, "locality_id": 20}
	c := map[string]int64{"country_id": 9, "region_id": 8}

	tests := []struct {
		name        string
		hierarchies []map[string]int64
		parent_id   int64
		expected    []int64
	}{
		{"no hierarchies", nil, 10, []int64{}},
		{"single hierarchy ignores parent", []map[string]int64{a}, 999, []int64{10, 2, 1}},
		{"first contains parent", []map[string]int64{a, b}, 10, []int64{10, 2, 1}},
		{"second contains parent", []map[string]int64{a, b}, 20, []int64{20, 2, 1}},
		{"shared ID picks the first", []map[string]int64{b, a}, 2, []int64{20, 2, 1}},
		{"unmatched parent merges", []map[string]int64{a, b}, -3, []int64{2, 1}},
		{"nothing in common", []map[string]int64{a, c}, -1, []int64{}},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			ids := AncestorIdsForLabel(&AncestorIdsForLabelOptions{
				Hierarchies: tt.hierarchies,
				Placetype:   "neighbourhood",
				ParentId:    tt.parent_id,
			})

			if !slices.Equal(ids, tt.expected) {
				t.Fatalf("Expected %v but got %v", tt.expected, ids)
			}
		})
	}
}

func TestAncestorIdsForLabelGenericStringIds(t *testing.T) {

	ids := AncestorIdsForLabelGeneric(&AncestorIdsForLabelOptionsGeneric[string]{
		Hierarchies: []map[string]string{
			{"country_id": "c", "region_id": "a"},
			{"country_id": "c", "region_id": "b"},
		},
		Placetype: "county",
		ParentId:  "b",
	})

	expected := []string{"b", "c"}

	if !slices.Equal(ids, expected) {
		t.Fatalf("Expected %v but got %v", expected, ids)
	}
}

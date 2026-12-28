package hierarchies

import (
	"maps"
	"testing"
)

func TestMergeCommonHierarchies(t *testing.T) {

	tests := []struct {
		name        string
		hierarchies []map[string]int64
		expected    map[string]int64
	}{
		{"empty", nil, nil},
		{"single", []map[string]int64{{"country_id": 1}}, map[string]int64{"country_id": 1}},
		{
			"keeps only identical values",
			[]map[string]int64{{"country_id": 1, "region_id": 2}, {"country_id": 1, "region_id": 3}},
			map[string]int64{"country_id": 1},
		},
		{
			"keeps only keys present everywhere",
			[]map[string]int64{{"country_id": 1, "region_id": 2}, {"country_id": 1, "region_id": 2}, {"country_id": 1, "county_id": 4}},
			map[string]int64{"country_id": 1},
		},
		{
			"missing key is not a zero value",
			[]map[string]int64{{"country_id": 0}, {"region_id": 2}},
			map[string]int64{},
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			merged := MergeCommonHierarchies(tt.hierarchies)

			if !maps.Equal(merged, tt.expected) || (merged == nil) != (tt.expected == nil) {
				t.Fatalf("Expected %v but got %v", tt.expected, merged)
			}
		})
	}
}

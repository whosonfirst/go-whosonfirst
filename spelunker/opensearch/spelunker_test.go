package opensearch

import (
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
)

func TestSPRProperties(t *testing.T) {

	s, err := NewSpelunkerRecordSPR([]byte(`{"wof:id":1,"geom:bbox":"1,2,3,4","wof:supersedes":[2],"wof:superseded_by":[3],"wof:belongsto":[4,5],"edtf:cessation":".."}`))

	if err != nil {
		t.Fatal(err)
	}

	bbox := []float64{s.MinLongitude(), s.MinLatitude(), s.MaxLongitude(), s.MaxLatitude()}

	if !slices.Equal(bbox, []float64{1, 2, 3, 4}) {
		t.Fatalf("Unexpected bounding box %v", bbox)
	}

	if !slices.Equal(s.Supersedes(), []int64{2}) || !slices.Equal(s.BelongsTo(), []int64{4, 5}) {
		t.Fatalf("Unexpected IDs %v %v", s.Supersedes(), s.BelongsTo())
	}

	ceased := s.IsCeased()

	if ceased.Flag() != 0 {
		t.Fatalf("Open-ended cessation should not be ceased, %d", ceased.Flag())
	}
}

func TestConcordanceQueries(t *testing.T) {

	s := &OpenSearchSpelunker{}

	tests := []struct {
		namespace string
		predicate string
		value     string
		want      string
	}{
		{"gn", "id", "123", "gn:id=123"},
		{"gn", "", "", "gn:*=*"},
		{"", "id", "", "*:id=*"},
		{"", "", "a*b", `*:*=a\*b`},
	}

	for _, test := range tests {

		q := s.hasConcordanceQuery(test.namespace, test.predicate, test.value, nil)

		var v map[string]any

		err := json.Unmarshal([]byte(q), &v)

		if err != nil {
			t.Fatalf("Invalid query %s, %v", q, err)
		}

		if !strings.Contains(q, jsonString(test.want)) {
			t.Fatalf("Expected %s in %s", test.want, q)
		}
	}

	facets := []*spelunker.Facet{spelunker.NewFacet("concordances_sources.keyword")}

	if s.facetsToAggregations(facets) == "" {
		t.Fatal("Concordance sources facet not supported")
	}
}

package util

import (
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

type testSPR struct {
	spr.StandardPlacesResult `json:"-"`
	Missing                  *string `json:"missing"`
	Flag                     bool    `json:"flag"`
	Ids                      []int64 `json:"ids"`
}

func TestSPRToMap(t *testing.T) {

	s := &testSPR{
		Flag: true,
		Ids:  []int64{1, 2},
	}

	attrs, err := SPRToMap(s)

	if err != nil {
		t.Fatalf("Failed to convert SPR to map, %v", err)
	}

	expected := map[string]string{
		"missing": "",
		"flag":    "true",
		"ids":     "1,2",
	}

	for k, v := range expected {

		if attrs[k] != v {
			t.Fatalf("Unexpected value for '%s': '%s'", k, attrs[k])
		}
	}
}

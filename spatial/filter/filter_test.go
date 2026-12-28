package filter

import (
	"testing"

	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/parser"
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
	"github.com/whosonfirst/go-whosonfirst/v5/flags/existential"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

const (
	defaultPath   = "101/736/545/101736545.geojson"
	alternatePath = "101/736/545/101736545-alt-quattroshapes.geojson"
)

// testSPR implements only the methods used by FilterSPR.
type testSPR struct {
	spr.StandardPlacesResult
	placetype   string
	path        string
	inception   string
	cessation   string
	current     int64
	deprecated  int64
	ceased      int64
	superseded  int64
	superseding int64
}

func testFlag(i int64) flags.ExistentialFlag {
	fl, _ := existential.NewKnownUnknownFlag(i)
	return fl
}

func testDate(str string) *edtf.EDTFDate {

	d, err := parser.ParseString(str)

	if err != nil {
		panic(err)
	}

	return d
}

func (s *testSPR) Id() string                           { return "101736545" }
func (s *testSPR) Placetype() string                    { return s.placetype }
func (s *testSPR) Path() string                         { return s.path }
func (s *testSPR) Inception() *edtf.EDTFDate            { return testDate(s.inception) }
func (s *testSPR) Cessation() *edtf.EDTFDate            { return testDate(s.cessation) }
func (s *testSPR) IsCurrent() flags.ExistentialFlag     { return testFlag(s.current) }
func (s *testSPR) IsDeprecated() flags.ExistentialFlag  { return testFlag(s.deprecated) }
func (s *testSPR) IsCeased() flags.ExistentialFlag      { return testFlag(s.ceased) }
func (s *testSPR) IsSuperseded() flags.ExistentialFlag  { return testFlag(s.superseded) }
func (s *testSPR) IsSuperseding() flags.ExistentialFlag { return testFlag(s.superseding) }

// newTestSPR returns a current, default geometry locality which existed from 2000 to 2010.
func newTestSPR() *testSPR {
	return &testSPR{
		placetype: "locality",
		path:      defaultPath,
		inception: "2000-01-01",
		cessation: "2010-12-31",
		current:   1,
	}
}

func checkFilter(t *testing.T, inputs *SPRInputs, record *testSPR, match bool) {

	t.Helper()

	f, err := NewSPRFilterFromInputs(inputs)

	if err != nil {
		t.Fatalf("Failed to create filter, %v", err)
	}

	err = FilterSPR(f, record)

	if match && err != nil {
		t.Fatalf("Expected record to match, %v", err)
	}

	if !match && err == nil {
		t.Fatal("Expected record not to match")
	}
}

func TestFilterExistentialFlags(t *testing.T) {

	fields := map[string]func(*SPRInputs, *testSPR, []int64, int64){
		"is current": func(i *SPRInputs, s *testSPR, accept []int64, v int64) {
			i.IsCurrent, s.current = accept, v
		},
		"is deprecated": func(i *SPRInputs, s *testSPR, accept []int64, v int64) {
			i.IsDeprecated, s.deprecated = accept, v
		},
		"is ceased": func(i *SPRInputs, s *testSPR, accept []int64, v int64) {
			i.IsCeased, s.ceased = accept, v
		},
		"is superseded": func(i *SPRInputs, s *testSPR, accept []int64, v int64) {
			i.IsSuperseded, s.superseded = accept, v
		},
		"is superseding": func(i *SPRInputs, s *testSPR, accept []int64, v int64) {
			i.IsSuperseding, s.superseding = accept, v
		},
	}

	tests := []struct {
		name   string
		accept []int64
		value  int64
		match  bool
	}{
		{"no filter", nil, -1, true},
		{"same", []int64{1}, 1, true},
		{"different", []int64{1}, 0, false},
		{"unknown is not false", []int64{0}, -1, false},
		{"any of", []int64{1, -1}, -1, true},
	}

	for field, set := range fields {

		for _, tt := range tests {

			t.Run(field+" "+tt.name, func(t *testing.T) {

				inputs := &SPRInputs{}
				record := newTestSPR()
				set(inputs, record, tt.accept, tt.value)

				checkFilter(t, inputs, record, tt.match)
			})
		}
	}
}

func TestFilterPlacetypes(t *testing.T) {

	tests := []struct {
		name   string
		accept []string
		record string
		match  bool
	}{
		{"no filter", nil, "locality", true},
		{"same", []string{"locality"}, "locality", true},
		{"different", []string{"region"}, "locality", false},
		{"any of", []string{"region", "locality"}, "locality", true},
		{"comma separated", []string{"region, locality"}, "locality", true},
		{"with definition URI", []string{"locality#whosonfirst://"}, "locality", true},
		{"unknown record placetype is not filtered", []string{"region"}, "bogus", true},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			record := newTestSPR()
			record.placetype = tt.record

			checkFilter(t, &SPRInputs{Placetypes: tt.accept}, record, tt.match)
		})
	}
}

func TestFilterDates(t *testing.T) {

	tests := []struct {
		name      string
		inception string
		cessation string
		record    [2]string // inception, cessation
		match     bool
	}{
		{"inception in year", "2000", "", [2]string{"2000-05-01", ".."}, true},
		{"inception outside year", "1999", "", [2]string{"2000-05-01", ".."}, false},
		{"inception in range", "1990/2000-01-01", "", [2]string{"2000-01-01", ".."}, true},
		{"inception after range", "1990/1999", "", [2]string{"2000-01-01", ".."}, false},
		{"cessation in range", "", "2010/2020", [2]string{"2000", "2010-12-31"}, true},
		{"cessation before range", "", "2011/2020", [2]string{"2000", "2010-12-31"}, false},
		{"both must match", "2000", "2020", [2]string{"2000", "2010"}, false},
		{"open cessation never matches a date", "", "2010", [2]string{"2000", ".."}, false},
		{"open cessation without a filter", "2000", "", [2]string{"2000", ".."}, true},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			record := newTestSPR()
			record.inception, record.cessation = tt.record[0], tt.record[1]

			inputs := &SPRInputs{InceptionDate: tt.inception, CessationDate: tt.cessation}
			checkFilter(t, inputs, record, tt.match)
		})
	}
}

func TestFilterAlternateGeometries(t *testing.T) {

	tests := []struct {
		name       string
		geometries []string
		labels     []string
		path       string
		match      bool
	}{
		{"no filter default", nil, nil, defaultPath, true},
		{"no filter alternate", nil, nil, alternatePath, true},
		{"all", []string{"all"}, nil, alternatePath, true},
		{"default accepts default", []string{"default"}, nil, defaultPath, true},
		{"default rejects alternate", []string{"default"}, nil, alternatePath, false},
		{"alt accepts alternate", []string{"alt"}, nil, alternatePath, true},
		{"alternate rejects default", []string{"alternate"}, nil, defaultPath, false},
		{"label", nil, []string{"quattroshapes"}, alternatePath, true},
		{"other label", nil, []string{"naturalearth"}, alternatePath, false},
		{"comma separated labels", nil, []string{"naturalearth,quattroshapes"}, alternatePath, true},
		{"labels reject default", nil, []string{"quattroshapes"}, defaultPath, false},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			record := newTestSPR()
			record.path = tt.path

			inputs := &SPRInputs{Geometries: tt.geometries, AlternateGeometries: tt.labels}
			checkFilter(t, inputs, record, tt.match)
		})
	}
}

func TestNewSPRFilterFromInputsErrors(t *testing.T) {

	tests := map[string]*SPRInputs{
		"placetype":  {Placetypes: []string{"bogus"}},
		"inception":  {InceptionDate: "bogus"},
		"cessation":  {CessationDate: "bogus"},
		"geometries": {Geometries: []string{"bogus"}},
	}

	for name, inputs := range tests {

		t.Run(name, func(t *testing.T) {

			_, err := NewSPRFilterFromInputs(inputs)

			if err == nil {
				t.Fatal("Expected an error")
			}
		})
	}
}

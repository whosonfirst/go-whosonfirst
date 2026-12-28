package spr

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
	wof_spr "github.com/whosonfirst/go-whosonfirst/v5/spr"
	_ "modernc.org/sqlite"
)

const testRecord = `{"type":"Feature","properties":{
	"wof:id":101, "wof:parent_id":102, "wof:name":"Test \"Place\"", "wof:placetype":"locality",
	"wof:country":"CA", "wof:repo":"whosonfirst-data-admin-ca", "src:geom":"test",
	"edtf:inception":"2001-02-03", "edtf:cessation":"2020", "edtf:deprecated":"2021-01-01",
	"mz:is_current":0,
	"wof:supersedes":[11,12], "wof:superseded_by":[13], "wof:belongsto":[102,103,104],
	"wof:lastmodified":1700000000
},"geometry":{"type":"Polygon","coordinates":[[[-2,1],[4,1],[4,3],[-2,3],[-2,1]]]}}`

const testAltRecord = `{"type":"Feature","properties":{
	"wof:id":101, "wof:repo":"whosonfirst-data-admin-ca", "src:geom":"quattroshapes",
	"src:alt_label":"quattroshapes"
},"geometry":{"type":"Point","coordinates":[5,6]}}`

func TestRetrieveSPRRoundTrip(t *testing.T) {

	ctx := context.Background()

	db, err := sql.Open("sqlite", ":memory:")

	if err != nil {
		t.Fatalf("Failed to open database, %v", err)
	}

	defer db.Close()

	// Each connection to ":memory:" is a separate database
	db.SetMaxOpenConns(1)

	spr_table, err := tables.NewSPRTableWithDatabaseAndOptions(ctx, db, &tables.SPRTableOptions{IndexAltFiles: true})

	if err != nil {
		t.Fatalf("Failed to create spr table, %v", err)
	}

	for _, body := range []string{testRecord, testAltRecord} {

		err := database_sql.IndexRecord(ctx, db, []byte(body), spr_table)

		if err != nil {
			t.Fatalf("Failed to index record, %v", err)
		}
	}

	expected, err := wof_spr.WhosOnFirstSPR([]byte(testRecord))

	if err != nil {
		t.Fatalf("Failed to derive SPR, %v", err)
	}

	s, err := RetrieveSPR(ctx, db, spr_table, 101, "")

	if err != nil {
		t.Fatalf("Failed to retrieve SPR, %v", err)
	}

	strs := map[string][2]string{
		"id":        {s.Id(), expected.Id()},
		"parent id": {s.ParentId(), expected.ParentId()},
		"name":      {s.Name(), expected.Name()},
		"placetype": {s.Placetype(), expected.Placetype()},
		"country":   {s.Country(), expected.Country()},
		"repo":      {s.Repo(), expected.Repo()},
		"path":      {s.Path(), expected.Path()},
		"inception": {s.Inception().String(), "2001-02-03"},
		"cessation": {s.Cessation().String(), "2020"},
	}

	for k, v := range strs {
		if v[0] != v[1] {
			t.Errorf("Unexpected %s '%s', expected '%s'", k, v[0], v[1])
		}
	}

	lists := map[string][2][]int64{
		"supersedes":    {s.Supersedes(), {11, 12}},
		"superseded by": {s.SupersededBy(), {13}},
		"belongs to":    {s.BelongsTo(), {102, 103, 104}},
	}

	for k, v := range lists {
		if !slices.Equal(v[0], v[1]) {
			t.Errorf("Unexpected %s %v, expected %v", k, v[0], v[1])
		}
	}

	flags := map[string][2]int64{
		"is current":     {s.IsCurrent().Flag(), 0},
		"is deprecated":  {s.IsDeprecated().Flag(), 1},
		"is ceased":      {s.IsCeased().Flag(), 1},
		"is superseded":  {s.IsSuperseded().Flag(), 1},
		"is superseding": {s.IsSuperseding().Flag(), 1},
		"lastmodified":   {s.LastModified(), 1700000000},
	}

	for k, v := range flags {
		if v[0] != v[1] {
			t.Errorf("Unexpected %s %d, expected %d", k, v[0], v[1])
		}
	}

	bounds := []float64{s.MinLongitude(), s.MinLatitude(), s.MaxLongitude(), s.MaxLatitude()}

	if !slices.Equal(bounds, []float64{-2, 1, 4, 3}) || s.Longitude() != expected.Longitude() || s.Latitude() != expected.Latitude() {
		t.Errorf("Unexpected geometry %v (%f, %f)", bounds, s.Longitude(), s.Latitude())
	}

	alt, err := RetrieveSPR(ctx, db, spr_table, 101, "quattroshapes")

	if err != nil {
		t.Fatalf("Failed to retrieve alt SPR, %v", err)
	}

	if alt.Name() != "101 alt geometry (quattroshapes)" || alt.Longitude() != 5 || alt.Latitude() != 6 {
		t.Errorf("Unexpected alt SPR '%s' (%f, %f)", alt.Name(), alt.Longitude(), alt.Latitude())
	}

	if alt.Path() != "101/101-alt-quattroshapes.geojson" {
		t.Errorf("Unexpected alt path '%s'", alt.Path())
	}

	if len(alt.Supersedes()) != 0 || len(alt.SupersededBy()) != 0 || len(alt.BelongsTo()) != 0 {
		t.Errorf("Expected empty lists for alt SPR, %v %v %v", alt.Supersedes(), alt.SupersededBy(), alt.BelongsTo())
	}

	_, err = RetrieveSPR(ctx, db, spr_table, 101, "missing")

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Expected sql.ErrNoRows, got %v", err)
	}
}

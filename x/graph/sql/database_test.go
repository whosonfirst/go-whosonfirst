package sql_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"testing"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph/memory"
	graph_sql "github.com/whosonfirst/go-whosonfirst/v5/x/graph/sql"
)

func TestGraphDatabases(t *testing.T) {

	ctx := t.Context()
	conn, err := sql.Open("sqlite", ":memory:")

	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetMaxOpenConns(1)

	_, err = graph_sql.NewDatabaseWithConnection(ctx, conn)

	if err == nil {
		t.Fatal("Accepted an empty schema")
	}

	list, err := tables.InitTables(ctx, conn, &tables.InitTablesOptions{GraphTables: true})

	if err != nil {
		t.Fatal(err)
	}

	g := graph.New()
	var features [][]byte

	for _, props := range []string{
		`"wof:id":0,"wof:parent_id":-1`,
		`"wof:id":10,"wof:parent_id":0,"wof:supersedes":["2"],"mz:is_current":0,"src:alt_label":"","wof:alt_label":null`,
		`"wof:id":2,"wof:parent_id":0,"wof:superseded_by":[10,42],"wof:belongsto":[8]`,
		`"wof:id":3,"wof:parent_id":-4,"wof:hierarchy":[{"region_id":8,"venue_id":3},{"region_id":8,"gallery_id":9}]`,
	} {
		body := fmt.Appendf(nil, `{"type":"Feature","properties":{%s,"wof:name":"Test","wof:placetype":"venue","wof:repo":"test","src:geom":"test"},"geometry":{"type":"Point","coordinates":[1,2]}}`, props)
		features = append(features, body)
		_, err = g.Add("test", "test.geojson", body)

		if err != nil {
			t.Fatal(err)
		}

		err = database_sql.IndexRecord(ctx, conn, body, list...)

		if err != nil {
			t.Fatal(err)
		}
	}

	db, err := graph_sql.NewDatabaseWithConnection(ctx, conn)

	if err != nil {
		t.Fatal(err)
	}

	_, err = conn.Exec(`INSERT INTO spr (id,parent_id,is_alt,alt_label) VALUES ('2',0,1,'other');
		INSERT INTO geojson (id,body,is_alt,alt_label) VALUES (2,'{}',1,'other')`)

	if err != nil {
		t.Fatal(err)
	}

	for name, backend := range map[string]graph.Database{
		"sqlite":        db,
		"memory":        memory.NewDatabase(g),
		"opensearch-v2": openSearchFixture(t, features, 2),
		"opensearch-v5": openSearchFixture(t, features, 5),
	} {
		t.Run(name, func(t *testing.T) {
			checkDatabase(t, backend)
		})
	}

	err = db.Close()

	if err != nil || conn.PingContext(ctx) != nil {
		t.Fatal("Closed a borrowed connection")
	}
}

func checkDatabase(t *testing.T, db graph.Database) {

	ctx := t.Context()
	rec, err := db.GetRecord(ctx, 0)

	if err != nil || rec.ID != 0 || rec.ParentID == nil || *rec.ParentID != -1 {
		t.Fatalf("Earth: %v, %v", rec, err)
	}

	count, err := db.CountChildren(ctx, 0)

	if err != nil || count != 2 {
		t.Fatalf("Expected two principal children, got %d, %v", count, err)
	}

	count, err = db.CountChildren(ctx, -4)

	if err != nil || count != 0 {
		t.Fatalf("Sentinel parent: %d, %v", count, err)
	}

	for offset, id := range []int64{2, 10} {
		children, err := db.GetChildren(ctx, 0, graph.Page{Offset: int64(offset), Limit: 1})

		if err != nil || len(children) != 1 || children[0].ID != id {
			t.Fatalf("Child page %d: %v, %v", offset, children, err)
		}
	}

	page := graph.Page{Limit: 10}
	members, err := db.GetMembers(ctx, 8, page)

	if err != nil || len(members) != 1 || members[0].ID != 3 || len(members[0].Hierarchies) != 2 {
		t.Fatalf("Hierarchy branches or membership lost: %v, %v", members, err)
	}

	members, err = db.GetMembers(ctx, 9, page)

	if err != nil || len(members) != 1 || members[0].ID != 3 {
		t.Fatalf("Missing custom gallery membership: %v, %v", members, err)
	}

	members, err = db.GetMembers(ctx, 3, page)

	if err != nil || len(members) != 0 {
		t.Fatalf("Included self as ancestor: %v, %v", members, err)
	}

	want := []graph.SupersessionDeclaration{
		{ID: 2, SupersededID: 2, SupersededByID: 10},
		{ID: 2, SupersededID: 2, SupersededByID: 42},
		{ID: 10, SupersededID: 2, SupersededByID: 10},
	}
	got, err := db.GetSupersessionDeclarations(ctx, 2)

	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("Lost declarations: %v, %v", got, err)
	}

	_, err = db.GetRecord(ctx, 42)

	if !errors.Is(err, graph.ErrNotFound) {
		t.Fatalf("Missing record: %v", err)
	}

	got, err = db.GetSupersessionDeclarations(ctx, 42)

	if err != nil || !slices.Equal(got, want[1:2]) {
		t.Fatalf("Lost incoming declaration to absent record: %v, %v", got, err)
	}

	_, err = db.GetChildren(ctx, 0, graph.Page{Offset: -1, Limit: 2})

	if err == nil {
		t.Fatal("Accepted negative page offset")
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = db.GetRecord(canceled, 0)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Expected cancellation, got %v", err)
	}
}

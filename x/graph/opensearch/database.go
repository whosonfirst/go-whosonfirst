// Package opensearch queries principal records in compatible v2 and v5
// Spelunker indexes. Reopen the database after changing the index mappings.
package opensearch

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"math"
	"strings"

	"github.com/opensearch-project/opensearch-go/v4/opensearchapi"
	"github.com/whosonfirst/go-whosonfirst/v5/database/opensearch/client"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
)

// Database reads graph declarations, not full GeoJSON features.
type Database struct {
	client    *opensearchapi.Client
	index     string
	caps      Capabilities
	principal clause
	keywords  map[string]string
}

var _ graph.Database = (*Database)(nil)

// NewDatabase opens an index using an opensearch://host:port/index client URI.
func NewDatabase(ctx context.Context, uri string) (*Database, error) {

	opts, err := client.ClientOptionsFromURI(ctx, uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse OpenSearch client options, %w", err)
	}

	cl, err := client.NewClientFromOptions(ctx, opts)

	if err != nil {
		return nil, fmt.Errorf("Failed to create OpenSearch client, %w", err)
	}

	return NewDatabaseWithClient(ctx, cl, opts.Index)
}

// NewDatabaseWithClient borrows a client and detects the index's query capabilities.
func NewDatabaseWithClient(ctx context.Context, cl *opensearchapi.Client, index string) (*Database, error) {

	if cl == nil || strings.TrimSpace(index) == "" || strings.ContainsAny(index, "/*,?") || index == "_all" {
		return nil, fmt.Errorf("Expected a client and a single OpenSearch index")
	}

	db := &Database{client: cl, index: index}
	err := db.inspect(ctx)

	if err != nil {
		return nil, err
	}

	return db, nil
}

type clause map[string]any

func term(field string, value any) clause {

	return clause{"term": clause{field: value}}
}

func (db *Database) principals(query clause) clause {

	if db.principal == nil {
		return query
	}
	return clause{"bool": clause{"filter": []clause{db.principal, query}}}
}

func (db *Database) search(ctx context.Context, body clause) (*opensearchapi.SearchHits, error) {

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	buf, err := json.Marshal(body)

	if err != nil {
		return nil, fmt.Errorf("Failed to encode graph query, %w", err)
	}

	rsp, err := db.client.Search(ctx, &opensearchapi.SearchReq{
		Indices: []string{db.index},
		Body:    bytes.NewReader(buf),
	})

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("Failed to query graph index %s, %w", db.index, err)
	}
	if rsp.Timeout || rsp.Shards.Failed != 0 || rsp.Errors {
		return nil, fmt.Errorf("Incomplete graph search in %s", db.index)
	}

	return &rsp.Hits, nil
}

func (db *Database) count(ctx context.Context, query clause) (int64, error) {

	hits, err := db.search(ctx, clause{"query": query, "size": 0, "track_total_hits": true})

	if err != nil {
		return 0, err
	}
	if hits.Total.Relation != "eq" {
		return 0, fmt.Errorf("Expected an exact graph count")
	}

	return int64(hits.Total.Value), nil
}

func (db *Database) GetRecord(ctx context.Context, id int64) (*graph.Record, error) {

	records, err := db.records(ctx, term("wof:id", id), graph.Page{Limit: 2})

	if err != nil {
		return nil, err
	}
	switch len(records) {
	case 0:
		return nil, graph.ErrNotFound
	case 1:
		return records[0], nil
	default:
		return nil, graph.ErrConflict
	}
}

func (db *Database) CountChildren(ctx context.Context, id int64) (int64, error) {

	if id < 0 {
		return 0, ctx.Err()
	}

	return db.count(ctx, db.principals(db.idTerm("wof:parent_id", id)))
}

func (db *Database) GetChildren(ctx context.Context, id int64, page graph.Page) ([]*graph.Record, error) {

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if id < 0 {
		return nil, page.Validate()
	}

	return db.records(ctx, db.idTerm("wof:parent_id", id), page)
}

func (db *Database) GetMembers(ctx context.Context, id int64, page graph.Page) ([]*graph.Record, error) {

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if id < 0 {
		return nil, page.Validate()
	}
	if db.caps.HierarchyIDs {
		return db.records(ctx, term("hierarchy_ids", id), page)
	}
	if len(db.caps.HierarchyPaths) == 0 {
		return nil, page.Validate()
	}

	roles := make([]clause, 0, len(db.caps.HierarchyPaths))
	for _, path := range db.caps.HierarchyPaths {
		roles = append(roles, db.idTerm(path, id))
	}
	query := clause{"bool": clause{
		"should": roles, "minimum_should_match": 1,
		"must_not": term("wof:id", id),
	}}
	return db.records(ctx, query, page)
}

// Use search_after beyond the default result window. Read the cursor from
// _source, not the client's float64 representation of numeric sort values.
func (db *Database) records(ctx context.Context, query clause, page graph.Page) ([]*graph.Record, error) {

	err := page.Validate()

	if err != nil {
		return nil, err
	}

	const batch = 1000
	body := clause{
		"query":            db.principals(query),
		"sort":             []clause{{"wof:id": "asc"}},
		"track_total_hits": false,
	}
	if page.Offset <= 10000-batch {
		body["from"] = page.Offset
		page.Offset = 0
	}

	var records []*graph.Record
	var last int64 = -1

	for len(records) < page.Limit {
		size := min(batch, page.Limit-len(records))
		if page.Offset > 0 {
			size = batch
		}
		body["size"] = size
		hits, err := db.search(ctx, body)

		if err != nil {
			return nil, err
		}

		for _, hit := range hits.Hits {
			rec, err := graph.NewRecordFromProperties(hit.Source)

			if err != nil {
				return nil, fmt.Errorf("Failed to decode graph document %s, %w", hit.ID, err)
			}
			if rec.ID <= last {
				return nil, fmt.Errorf("Unexpected graph ID %d after %d, %w", rec.ID, last, graph.ErrConflict)
			}
			last = rec.ID
			if page.Offset > 0 {
				page.Offset--
				continue
			}
			records = append(records, rec)
			if len(records) == page.Limit {
				break
			}
		}
		if len(hits.Hits) < size {
			break
		}
		delete(body, "from")
		body["search_after"] = []int64{last}
	}

	return records, nil
}

func (db *Database) GetSupersessionDeclarations(ctx context.Context, id int64) ([]graph.SupersessionDeclaration, error) {

	query := clause{"bool": clause{"should": []clause{
		term("wof:id", id),
		db.idTerm("wof:supersedes", id),
		db.idTerm("wof:superseded_by", id),
	}, "minimum_should_match": 1}}
	records, err := db.records(ctx, query, graph.Page{Limit: math.MaxInt})

	if err != nil {
		return nil, err
	}

	var out []graph.SupersessionDeclaration
	for _, rec := range records {
		for _, d := range rec.SupersessionDeclarations() {
			if d.SupersededID == id || d.SupersededByID == id {
				out = append(out, d)
			}
		}
	}

	return out, nil
}

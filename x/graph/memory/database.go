// Package memory adapts a materialized source graph to graph.Database.
package memory

import (
	"context"
	"slices"

	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
)

// Database retains one representative per unambiguous ID without changing
// the source graph. Conflicts never contribute stale reverse links.
type Database struct {
	records      map[int64]*graph.Record
	children     map[int64][]*graph.Record
	members      map[int64][]*graph.Record
	declarations map[int64][]graph.SupersessionDeclaration
}

// NewDatabase indexes a completed graph. Do not modify its records afterward.
func NewDatabase(g *graph.Graph) *Database {

	return NewDatabaseWithConflicts(g, nil)
}

// NewDatabaseWithConflicts also rejects IDs with conflicting application metadata.
func NewDatabaseWithConflicts(g *graph.Graph, conflicts map[int64]bool) *Database {

	db := &Database{
		records:      make(map[int64]*graph.Record),
		children:     make(map[int64][]*graph.Record),
		members:      make(map[int64][]*graph.Record),
		declarations: make(map[int64][]graph.SupersessionDeclaration),
	}

	for _, id := range g.IDs() {
		copies := g.Records(id)
		rec := copies[0]

		conflict := conflicts[id] || slices.ContainsFunc(copies[1:], func(other *graph.Record) bool {
			return !rec.SameDeclarations(*other)
		})

		if conflict {
			db.records[id] = nil
			continue
		}

		db.records[id] = rec

		if rec.ParentID != nil && *rec.ParentID >= 0 {
			parent := *rec.ParentID
			db.children[parent] = append(db.children[parent], rec)
		}

		for _, ancestor := range rec.AncestorIDs() {
			db.members[ancestor] = append(db.members[ancestor], rec)
		}

		for _, d := range rec.SupersessionDeclarations() {
			db.declarations[id] = append(db.declarations[id], d)

			for _, other := range []int64{d.SupersededID, d.SupersededByID} {
				if other != id {
					db.declarations[other] = append(db.declarations[other], d)
				}
			}
		}
	}

	return db
}

func (db *Database) GetRecord(ctx context.Context, id int64) (*graph.Record, error) {

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	rec, ok := db.records[id]

	if !ok {
		return nil, graph.ErrNotFound
	}
	if rec == nil {
		return nil, graph.ErrConflict
	}

	return rec, nil
}

func (db *Database) CountChildren(ctx context.Context, id int64) (int64, error) {

	return int64(len(db.children[id])), ctx.Err()
}

func recordsPage(ctx context.Context, records []*graph.Record, page graph.Page) ([]*graph.Record, error) {

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	err := page.Validate()

	if err != nil {
		return nil, err
	}

	start := min(page.Offset, int64(len(records)))
	rest := records[start:]
	return slices.Clone(rest[:min(len(rest), page.Limit)]), nil
}

func (db *Database) GetChildren(ctx context.Context, id int64, page graph.Page) ([]*graph.Record, error) {

	return recordsPage(ctx, db.children[id], page)
}

func (db *Database) GetMembers(ctx context.Context, id int64, page graph.Page) ([]*graph.Record, error) {

	return recordsPage(ctx, db.members[id], page)
}

func (db *Database) GetSupersessionDeclarations(ctx context.Context, id int64) ([]graph.SupersessionDeclaration, error) {

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	return slices.Clone(db.declarations[id]), nil
}

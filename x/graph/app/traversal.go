package app

import (
	"context"
	"fmt"
	"sort"

	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
)

const childPageSize = 100

func (data *snapshot) neighborhood(ctx context.Context, vars *recordTemplateVars, limit int, offset int64) ([]byte, error) {

	count, err := data.db.CountChildren(ctx, vars.ID)

	if err != nil {
		return nil, fmt.Errorf("Failed to count children, %w", err)
	}

	vars.ChildCount = count
	var nodes []*Record

	if vars.IncludeChildren && count > 0 {
		page := graph.Page{Limit: limit}
		list := count > int64(limit)

		if list {
			page.Limit = childPageSize
			page.Offset = min(offset, (count-1)/childPageSize*childPageSize)
			vars.Offset = page.Offset
			vars.Previous = max(0, page.Offset-childPageSize)

			if count-page.Offset > childPageSize {
				vars.Next = page.Offset + childPageSize
			}
		}

		docs, err := data.db.GetChildren(ctx, vars.ID, page)

		if err != nil {
			return nil, fmt.Errorf("Failed to read children, %w", err)
		}

		for _, doc := range docs {
			rec, err := data.lookup(ctx, doc.ID, doc)

			if err != nil {
				return nil, err
			}

			nodes = append(nodes, rec)
		}

		if list {
			// Preserve the original alphabetical order for a single list.
			if count <= childPageSize {
				sort.SliceStable(nodes, func(i, j int) bool {
					return nodes[i].Name < nodes[j].Name
				})
			}

			vars.Children = nodes
			nodes = nil
		}
	}

	visible, err := data.visibleIDs(ctx, vars.ID, vars.Depth, nodes)

	if err != nil {
		return nil, err
	}

	return data.buildDOT(vars.ID, visible), nil
}

func (app *snapshot) visibleIDs(ctx context.Context, center_id int64, depth int, children []*Record) (map[int64]bool, error) {

	visible := make(map[int64]bool)

	type queue_item struct {
		id   int64
		dist int
	}

	queue := []queue_item{{id: center_id, dist: 0}}
	visible[center_id] = true
	for _, child := range children {
		if !visible[child.ID] {
			visible[child.ID] = true
			queue = append(queue, queue_item{id: child.ID, dist: 1})
		}
	}

	for len(queue) > 0 {
		item := queue[0]
		queue = queue[1:]

		rec, err := app.lookup(ctx, item.id, nil)

		if err != nil {
			return nil, err
		}

		if item.dist >= depth || rec == nil {
			continue
		}

		neighbors := make([]int64, 0)

		if rec.ParentID != nil && *rec.ParentID >= 0 {
			neighbors = append(neighbors, *rec.ParentID)
		}

		for _, id := range rec.Supersedes {
			neighbors = append(neighbors, id)
		}

		for _, id := range rec.SupersededBy {
			neighbors = append(neighbors, id)
		}

		for _, next_id := range neighbors {
			if !visible[next_id] {
				visible[next_id] = true
				queue = append(queue, queue_item{id: next_id, dist: item.dist + 1})
			}
		}
	}

	// Walk wof:parent_id upward for every visible node so parallel lineages
	// (such as superseded terminals and concourses) always connect all the way
	// up to the configured boundary. The edge pass below automatically draws
	// parent and supersession edges between all visible nodes.
	parent_queue := make([]int64, 0, len(visible))

	for id := range visible {
		parent_queue = append(parent_queue, id)
	}

	for len(parent_queue) > 0 {
		id := parent_queue[0]
		parent_queue = parent_queue[1:]

		rec := app.records[id]

		if rec == nil || rec.ParentID == nil || *rec.ParentID < 0 {
			continue
		}

		if app.stopAtParent != nil && app.stopAtParent(rec) {
			continue
		}

		if visible[*rec.ParentID] {
			continue
		}

		_, err := app.lookup(ctx, *rec.ParentID, nil)

		if err != nil {
			return nil, err
		}

		visible[*rec.ParentID] = true
		parent_queue = append(parent_queue, *rec.ParentID)
	}
	return visible, nil
}

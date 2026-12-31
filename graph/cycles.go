package graph

import "slices"

// ParentCycles returns groups of mutually reachable IDs in the direct parent graph.
func (g *Graph) ParentCycles() [][]int64 {

	edges := make(map[int64][]int64)
	for id, records := range g.records {
		for _, r := range records {
			if r.ParentID != nil && *r.ParentID >= 0 {
				edges[id] = append(edges[id], *r.ParentID)
			}
		}
	}
	return cycles(g.IDs(), edges)
}

// SupersessionCycles follows both declarations in chronological order, even
// when a reciprocal link is missing. It never adds links to the records.
func (g *Graph) SupersessionCycles() [][]int64 {

	edges := make(map[int64][]int64)
	for id, records := range g.records {
		for _, r := range records {
			edges[id] = append(edges[id], r.SupersededBy...)
			for _, old := range r.Supersedes {
				edges[old] = append(edges[old], id)
			}
		}
	}
	return cycles(g.IDs(), edges)
}

// Tarjan's algorithm finds every participant, not just the edge closing a
// cycle. A single vertex is cyclic only if it has a self-reference.
func cycles(ids []int64, edges map[int64][]int64) [][]int64 {

	var groups [][]int64
	var stack []int64
	index := make(map[int64]int)
	low := make(map[int64]int)
	active := make(map[int64]bool)
	var visit func(int64)
	visit = func(id int64) {
		index[id] = len(index) + 1
		low[id] = index[id]
		stack = append(stack, id)
		active[id] = true

		for _, next := range edges[id] {
			if index[next] == 0 {
				visit(next)
				low[id] = min(low[id], low[next])
			} else if active[next] {
				low[id] = min(low[id], index[next])
			}
		}
		if low[id] != index[id] {
			return
		}

		var group []int64
		for {
			last := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			active[last] = false
			group = append(group, last)
			if last == id {
				break
			}
		}
		if len(group) > 1 || slices.Contains(edges[id], id) {
			slices.Sort(group)
			groups = append(groups, group)
		}
	}
	for _, id := range ids {
		if index[id] == 0 {
			visit(id)
		}
	}
	return groups
}

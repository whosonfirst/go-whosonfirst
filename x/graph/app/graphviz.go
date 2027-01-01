package app

import (
	"bytes"
	"fmt"
	"slices"
	"sort"
	"strings"
)

func (app *snapshot) buildDOT(center_id int64, visible map[int64]bool) []byte {

	ids := make([]int64, 0, len(visible))

	for id := range visible {
		ids = append(ids, id)
	}

	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})

	var buf bytes.Buffer

	fmt.Fprintln(&buf, "digraph ego {")
	fmt.Fprintln(&buf, "  graph [rankdir=BT, splines=ortho, nodesep=0.5, ranksep=0.65, pad=0.35];")
	fmt.Fprintln(&buf, "  node [shape=box, style=\"rounded,filled\", fontname=\"Helvetica\", fontsize=10, penwidth=1.6];")
	fmt.Fprintln(&buf, "  edge [arrowsize=0.65];")

	// Helper returning the placetype key used to group nodes onto the same rank.
	placetypeKey := func(id int64) string {
		rec, ok := app.records[id]
		if !ok {
			return ""
		}
		return rec.displayPlacetype()
	}

	// Build each rank=same placetype group ordered oldest -> newest along
	// superseded_by chains (falling back to inception date, then ID) so that
	// superseded_by arrows read left-to-right.
	by_placetype := make(map[string][]int64)

	for _, id := range ids {
		pt_key := placetypeKey(id)

		if pt_key == "" {
			continue
		}

		by_placetype[pt_key] = append(by_placetype[pt_key], id)
	}

	pt_keys := make([]string, 0, len(by_placetype))

	for k := range by_placetype {
		pt_keys = append(pt_keys, k)
	}

	sort.Strings(pt_keys)

	order_index := make(map[int64]int)

	for _, k := range pt_keys {
		group := by_placetype[k]

		if len(group) < 2 {
			continue
		}

		in_group := make(map[int64]bool, len(group))
		for _, id := range group {
			in_group[id] = true
		}

		// Topological sort along same-group superseded_by edges (with Kahn's
		// algorithm, picking the earliest inception / smallest ID first).
		indegree := make(map[int64]int, len(group))
		adj := make(map[int64][]int64, len(group))

		for _, id := range group {
			indegree[id] = 0
		}

		for _, id := range group {
			rec := app.records[id]
			for _, next_id := range rec.SupersededBy {
				if in_group[next_id] && next_id != id {
					adj[id] = append(adj[id], next_id)
					indegree[next_id]++
				}
			}
		}

		lessNode := func(a, b int64) bool {
			ra := app.records[a]
			rb := app.records[b]
			if ra.Inception != rb.Inception {
				return ra.Inception < rb.Inception
			}
			return a < b
		}

		ordered := make([]int64, 0, len(group))
		ready := make([]int64, 0, len(group))

		for _, id := range group {
			if indegree[id] == 0 {
				ready = append(ready, id)
			}
		}

		for len(ready) > 0 {
			sort.Slice(ready, func(i, j int) bool {
				return lessNode(ready[i], ready[j])
			})
			cur := ready[0]
			ready = ready[1:]
			ordered = append(ordered, cur)

			for _, next_id := range adj[cur] {
				indegree[next_id]--
				if indegree[next_id] == 0 {
					ready = append(ready, next_id)
				}
			}
		}

		// Append any remaining nodes (in case of a cycle) deterministically.
		if len(ordered) < len(group) {
			seen := make(map[int64]bool, len(ordered))
			for _, id := range ordered {
				seen[id] = true
			}
			rest := make([]int64, 0)
			for _, id := range group {
				if !seen[id] {
					rest = append(rest, id)
				}
			}
			sort.Slice(rest, func(i, j int) bool {
				return lessNode(rest[i], rest[j])
			})
			ordered = append(ordered, rest...)
		}

		by_placetype[k] = ordered
		for idx, id := range ordered {
			order_index[id] = idx
		}
	}

	// Emit nodes ordered by rank group position first so Graphviz's initial
	// left-to-right placement matches supersession chronology.
	node_order := slices.Clone(ids)
	sort.Slice(node_order, func(i, j int) bool {
		ki := placetypeKey(node_order[i])
		kj := placetypeKey(node_order[j])
		if ki == kj {
			oi, oki := order_index[node_order[i]]
			oj, okj := order_index[node_order[j]]
			if oki && okj && oi != oj {
				return oi < oj
			}
		}
		return node_order[i] < node_order[j]
	})

	for _, id := range node_order {
		rec, ok := app.records[id]
		is_center := id == center_id

		if !ok {
			label := fmt.Sprintf("%d\n(missing / external)", id)
			if app.conflicts[id] {
				label = fmt.Sprintf("%d\n(conflicting records)", id)
			}
			fmt.Fprintf(&buf, "  %s [label=%s, color=\"#b45309\", fillcolor=\"#fffbeb\", style=\"rounded,dotted,filled\", URL=\"id/%d\"];\n", dotQuote(nodeID(id)), dotQuote(label), id)
			continue
		}

		pt := rec.Placetype

		if rec.PreferredPlacetype != "" && rec.Placetype != "" && rec.PreferredPlacetype != rec.Placetype {
			pt = fmt.Sprintf("%s (%s)", rec.PreferredPlacetype, rec.Placetype)
		} else if rec.PreferredPlacetype != "" {
			pt = rec.PreferredPlacetype
		}

		dates := fmt.Sprintf("%s – %s", rec.Inception, rec.Cessation)
		label := fmt.Sprintf("%d\n%s\n%s\n%s", rec.ID, rec.Name, pt, dates)

		color := "#1d4ed8"
		fill := "#ffffff"
		style := "rounded,filled"

		if rec.Deprecated != "" {
			label = fmt.Sprintf("%s\ndeprecated: %s", label, rec.Deprecated)
			color = "#dc2626"
			fill = "#fef2f2"
			style = "rounded,dashed,filled"
		} else if rec.IsCurrent == 0 {
			color = "#6b7280"
			fill = "#f9fafb"
			style = "rounded,dashed,filled"
		}

		if is_center {
			fill = "#eff6ff"
		}

		penwidth := "1.6"

		if is_center {
			penwidth = "2.8"
		}

		fmt.Fprintf(&buf, "  %s [label=%s, color=%s, fillcolor=%s, style=%s, penwidth=%s, URL=\"id/%d\"];\n",
			dotQuote(nodeID(id)), dotQuote(label), dotQuote(color), dotQuote(fill), dotQuote(style), penwidth, id)
	}

	for _, id := range node_order {
		rec, ok := app.records[id]

		if !ok {
			continue
		}

		if rec.ParentID != nil && *rec.ParentID >= 0 && visible[*rec.ParentID] {
			fmt.Fprintf(&buf, "  %q -> %q [color=\"#111827\", penwidth=1.4];\n", nodeID(id), nodeID(*rec.ParentID))
		}

		pt_key := placetypeKey(id)

		for _, next_id := range rec.SupersededBy {
			if !visible[next_id] {
				continue
			}

			if pt_key != "" && pt_key == placetypeKey(next_id) {
				fmt.Fprintf(&buf, "  %q -> %q [color=\"#2563eb\", penwidth=1.2, weight=10];\n", nodeID(id), nodeID(next_id))
			} else {
				fmt.Fprintf(&buf, "  %q -> %q [color=\"#2563eb\", penwidth=1.2, constraint=false];\n", nodeID(id), nodeID(next_id))
			}
		}

		for _, prev_id := range rec.Supersedes {
			if visible[prev_id] {
				fmt.Fprintf(&buf, "  %q -> %q [color=\"#64748b\", style=dashed, penwidth=1.0, arrowsize=0.55, constraint=false];\n", nodeID(id), nodeID(prev_id))
			}
		}
	}

	// Emit rank=same groups in the topologically sorted left-to-right order.
	for _, k := range pt_keys {
		group := by_placetype[k]

		if len(group) < 2 {
			continue
		}

		fmt.Fprint(&buf, "  { rank=same;")

		for _, id := range group {
			fmt.Fprintf(&buf, " %q;", nodeID(id))
		}

		fmt.Fprintln(&buf, " }")
	}

	fmt.Fprintln(&buf, "}")

	return buf.Bytes()
}

func nodeID(id int64) string {

	return fmt.Sprintf("n%d", id)
}

// dotQuote wraps s in double quotes using Graphviz DOT escaping rules rather
// than Go's %q, which emits \xNN/\uNNNN/\U00NNNNNN escapes DOT does not parse.
func dotQuote(s string) string {

	var buf strings.Builder
	buf.Grow(len(s) + 2)
	buf.WriteByte('"')

	for _, r := range s {
		switch r {
		case '\\':
			buf.WriteString(`\\`)
		case '"':
			buf.WriteString(`\"`)
		case '\n':
			buf.WriteString(`\n`)
		case '\r':
			buf.WriteString(`\r`)
		case '\t':
			buf.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				buf.WriteByte(' ')
			} else {
				buf.WriteRune(r)
			}
		}
	}

	buf.WriteByte('"')
	return buf.String()
}

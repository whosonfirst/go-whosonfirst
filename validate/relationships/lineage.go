package relationships

import (
	"fmt"
	"maps"
	"slices"
)

func (v *Validation) checkLineages() {

	// A custom placetype name and an external string ID can both contain colons.
	type lineage struct {
		// placetype selects the rule for this group.
		placetype string
		// key identifies the entity whose phases are being compared.
		key string
	}

	groups := make(map[lineage][]*record)
	record_ids := maps.Keys(v.unique)
	ids := slices.Sorted(record_ids)

	for _, id := range ids {
		r := v.unique[id]

		if r.LogicalKey != "" && r.Deprecated == "" {
			group := lineage{r.TypeName, r.LogicalKey}
			groups[group] = append(groups[group], r)
		}
	}

	for identity, group := range groups {
		if len(group) < 2 {
			continue
		}

		key := identity.key
		rule := v.options.Lineages[identity.placetype]

		if rule.RequireConnected && !connected(group) {
			msg := fmt.Sprintf("%s has disconnected records in the loaded non-deprecated lineage", key)
			v.add(group[0], "lineage_disconnected", "warning", "", msg)
		}

		heads := make([]int64, 0)
		tails := make([]int64, 0)

		for _, r := range group {
			if len(r.Supersedes) == 0 {
				heads = append(heads, r.ID)
			}

			if len(r.SupersededBy) == 0 {
				tails = append(tails, r.ID)
			}
		}

		if rule.SingleHead && len(heads) > 1 {
			msg := fmt.Sprintf("%s has %d records with no wof:supersedes: %v", key, len(heads), heads)
			v.add(group[0], "lineage_multiple_heads", "error", "", msg)
		}

		if rule.SingleTail && len(tails) > 1 {
			msg := fmt.Sprintf("%s has %d records with no wof:superseded_by: %v", key, len(tails), tails)
			v.add(group[0], "lineage_multiple_tails", "error", "", msg)
		}
	}
}

// Direction matters for cycles, but either declaration connects two phases.
func connected(group []*record) bool {

	neighbors := make(map[int64][]int64, len(group))

	for _, r := range group {
		neighbors[r.ID] = nil
	}

	for _, r := range group {
		related := slices.Concat(r.Supersedes, r.SupersededBy)

		for _, id := range related {
			if id == r.ID {
				continue
			}

			_, ok := neighbors[id]

			if ok {
				neighbors[r.ID] = append(neighbors[r.ID], id)
				neighbors[id] = append(neighbors[id], r.ID)
			}
		}
	}

	start := group[0].ID
	visited := make(map[int64]bool, len(group))
	visited[start] = true
	queue := []int64{start}

	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]

		for _, next := range neighbors[id] {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	return len(visited) == len(group)
}

package relationships

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
)

func hierarchyContains(h map[string]int64, id int64) bool {

	for _, ancestor := range h {
		if ancestor == id {
			return true
		}
	}

	return false
}

func (v *Validation) checkRecord(r *record, g *graph.Graph) {

	parent := v.checkParent(r, g)
	v.checkPlacetype(r, parent)
	v.checkCurrentStatus(r)
	v.checkSupersession(r, g, "wof:supersedes", r.Supersedes)
	v.checkSupersession(r, g, "wof:superseded_by", r.SupersededBy)
}

func (v *Validation) checkParent(r *record, g *graph.Graph) *record {

	if r.ParentID == nil || *r.ParentID < 0 {
		return nil
	}

	id := *r.ParentID
	parent := v.unique[id]

	if parent == nil {
		copies := g.Records(id)

		if len(copies) == 0 {
			msg := fmt.Sprintf("wof:parent_id %d is not in the loaded repositories", id)
			v.add(r, "missing_parent", "warning", "wof:parent_id", msg)
		}
	}

	found := false

	for _, h := range r.Hierarchies {
		if hierarchyContains(h, id) {
			found = true
			break
		}
	}

	if len(r.Hierarchies) > 0 && !found {
		msg := fmt.Sprintf("wof:parent_id %d does not appear in wof:hierarchy", id)
		v.add(r, "hierarchy_parent_mismatch", "error", "wof:hierarchy", msg)
	}

	if parent == nil {
		return nil
	}

	v.checkHierarchies(r, parent)

	active_child := r.IsCurrent == 1 && r.Deprecated == ""
	inactive_parent := parent.Deprecated != "" || parent.IsCurrent == 0

	if active_child && inactive_parent {
		severity := "warning"

		if v.options.InactiveParentIsError {
			severity = "error"
		}

		msg := fmt.Sprintf("current child of parent %d (%s) with mz:is_current=%d deprecated=%q",
			id, parent.TypeName, parent.IsCurrent, parent.Deprecated)
		v.add(r, "active_child_inactive_parent", severity, "mz:is_current", msg)
	}

	return parent
}

func (v *Validation) checkPlacetype(r, parent *record) {

	if r.TypeName == "" {
		return
	}

	spec := v.options.Specification
	child_pt, err := spec.GetPlacetypeByName(r.TypeName)

	if err != nil {
		property := v.options.PlacetypeProperty
		msg := fmt.Sprintf("unknown %s %q", property, r.TypeName)
		v.add(r, "placetype_unknown", "warning", property, msg)
		return
	}

	if parent == nil || parent.TypeName == "" {
		return
	}

	parent_pt, err := spec.GetPlacetypeByName(parent.TypeName)

	if err != nil {
		// The parent's own check reports its unknown placetype.
		return
	}

	if !v.options.validParent(child_pt, parent_pt) {
		msg := fmt.Sprintf("placetype %q cannot be parented by %q (parent %d)", r.TypeName, parent.TypeName, parent.ID)
		v.add(r, "placetype_invalid", "error", "wof:parent_id", msg)
	}
}

func (v *Validation) checkCurrentStatus(r *record) {

	if r.IsCurrent != 1 {
		return
	}

	if r.Deprecated != "" {
		msg := fmt.Sprintf("mz:is_current is 1 even though edtf:deprecated is %q", r.Deprecated)
		v.add(r, "is_current_inconsistent", "error", "mz:is_current", msg)
	}

	if len(r.SupersededBy) > 0 {
		msg := fmt.Sprintf("mz:is_current is 1 even though wof:superseded_by is %v", r.SupersededBy)
		v.add(r, "is_current_inconsistent", "error", "mz:is_current", msg)
	}
}

func (v *Validation) checkSupersession(r *record, g *graph.Graph, prop string, ids []int64) {

	for _, id := range ids {
		target := v.unique[id]

		if target == nil {
			copies := g.Records(id)

			if len(copies) == 0 {
				msg := fmt.Sprintf("%s references %d, which is not in the loaded repositories", prop, id)
				v.add(r, "supersedes_missing", "warning", prop, msg)
			}

			continue
		}

		reciprocal := "wof:superseded_by"
		back := target.SupersededBy

		if prop == "wof:superseded_by" {
			reciprocal = "wof:supersedes"
			back = target.Supersedes
		}

		if !slices.Contains(back, r.ID) {
			msg := fmt.Sprintf("lists %d in %s, but %d does not list %d in %s", id, prop, id, r.ID, reciprocal)
			v.add(r, "supersedes_asymmetric", "error", prop, msg)
		}
	}
}

func hierarchyDifferences(child_id int64, child, parent map[string]int64) ([]string, bool) {

	differences := make([]string, 0)
	self_only := true
	roles := maps.Keys(parent)
	keys := slices.Sorted(roles)

	for _, key := range keys {
		expected := parent[key]
		actual, ok := child[key]

		if !ok {
			self_only = false
			diff := fmt.Sprintf("missing %s=%d", key, expected)
			differences = append(differences, diff)
			continue
		}

		if actual == expected {
			continue
		}

		if actual != child_id {
			self_only = false
		}

		diff := fmt.Sprintf("%s=%d (parent has %d)", key, actual, expected)
		differences = append(differences, diff)
	}

	return differences, self_only
}

func (v *Validation) checkHierarchies(child, parent *record) {

	if len(parent.Hierarchies) == 0 {
		return
	}

	for i, h := range child.Hierarchies {
		// Do not combine keys from distinct geographic contexts. Report the
		// smallest set of differences against any single parent context.
		var best []string
		best_self := false

		for _, ph := range parent.Hierarchies {
			differences, self_only := hierarchyDifferences(child.ID, h, ph)
			prefer_collision := len(differences) == len(best) && self_only && !best_self

			if best == nil || len(differences) < len(best) || prefer_collision {
				best = differences
				best_self = self_only
			}

			if len(best) == 0 {
				break
			}
		}

		if len(best) == 0 {
			continue
		}

		details := strings.Join(best, ", ")
		msg := fmt.Sprintf("wof:hierarchy[%d] differs from parent %d: %s", i, parent.ID, details)

		if best_self {
			v.add(child, "hierarchy_role_collision", "warning", "wof:hierarchy", msg)
			continue
		}

		f := v.add(child, "hierarchy_stale", "error", "wof:hierarchy", msg)

		if !v.canRepair(child) || !v.canRepair(parent) {
			continue
		}

		f.repair = hierarchyRepair(child, parent, i, v.options.UpdateBelongsTo)
		f.Repairable = f.repair != nil

		if f.Repairable && len(f.repair.members) > 0 && slices.Contains(child.Controlled, "wof:belongsto") {
			f.Controlled = true
		}
	}
}

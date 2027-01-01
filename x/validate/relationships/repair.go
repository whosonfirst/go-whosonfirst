package relationships

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"time"
)

// Change sets a numeric value at a path relative to the feature properties.
type Change struct {
	// Path is an SJSON path relative to the feature's properties object.
	Path string
	// Value is the integer to set at Path.
	Value int64
}

type repair struct {
	// witness is the supporting parent or successor, if needed.
	witness *record
	// reason explains why the edit is justified.
	reason string
	// changes lists the direct edits supported by one finding.
	changes []Change
	// members holds inherited IDs awaiting deduplication across branches.
	members []int64
}

// Only use simple role names as literal SJSON path components.
var hierarchy_role = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_:-]*$`)

func (v *Validation) canRepair(r *record) bool {

	return r != nil && r.FeatureID != nil && !v.blocked[r.ID]
}

func hierarchyRepair(child, parent *record, index int, update_members bool) *repair {

	h := child.Hierarchies[index]

	if h == nil {
		return nil
	}

	// A direct parent need not apply to every location of a multi-location record.
	if len(child.Hierarchies) > 1 && !hierarchyContains(h, parent.ID) {
		return nil
	}

	// The closest branch in the diagnostic is not necessarily compatible.
	// Every compatible branch must imply exactly the same additions.
	var additions map[string]int64
	for _, branch := range parent.Hierarchies {
		missing := make(map[string]int64)
		compatible := true

		for key, id := range branch {
			actual, exists := h[key]

			if exists && actual != id {
				compatible = false
				break
			}

			if !exists {
				missing[key] = id
			}
		}

		if !compatible {
			continue
		}

		if additions != nil && !maps.Equal(additions, missing) {
			return nil
		}

		additions = missing
	}

	if len(additions) == 0 {
		return nil
	}

	fix := &repair{
		witness: parent,
		reason:  fmt.Sprintf("parent %d", parent.ID),
	}

	roles := maps.Keys(additions)
	keys := slices.Sorted(roles)

	for _, key := range keys {
		id := additions[key]

		if id == child.ID || !hierarchy_role.MatchString(key) {
			return nil
		}

		path := fmt.Sprintf("wof:hierarchy.%d.%s", index, key)
		change := Change{Path: path, Value: id}
		fix.changes = append(fix.changes, change)

		if update_members && id >= 0 && !slices.Contains(child.BelongsTo, id) {
			fix.members = append(fix.members, id)
		}
	}

	return fix
}

func (v *Validation) markStatusRepairs() {

	// A second successor may be declared only on the newer record.
	ambiguous := make(map[int64]bool)

	for _, newer := range v.documents {
		for _, old_id := range newer.Supersedes {
			old := v.unique[old_id]

			if old != nil && !slices.Contains(old.SupersededBy, newer.ID) {
				ambiguous[old_id] = true
			}
		}
	}

	now := time.Now()

	for i := range v.findings {
		f := &v.findings[i]

		if f.Check != "is_current_inconsistent" {
			continue
		}

		r := v.unique[f.ID]

		if !v.canRepair(r) {
			continue
		}

		fix := new(repair)

		if r.Deprecated != "" {
			// An unknown, approximate or future date needs editorial review.
			date, err := time.Parse(time.DateOnly, r.Deprecated)

			if err != nil || date.After(now) {
				continue
			}

			fix.reason = "edtf:deprecated=" + r.Deprecated
		} else {
			if len(r.SupersededBy) != 1 || ambiguous[r.ID] {
				continue
			}

			next_id := r.SupersededBy[0]
			next := v.unique[next_id]

			if !v.canRepair(next) || next.Deprecated != "" {
				continue
			}

			if !slices.Contains(next.Supersedes, r.ID) {
				continue
			}

			fix.witness = next
			fix.reason = fmt.Sprintf("reciprocal successor %d", next.ID)
		}

		fix.changes = []Change{{Path: "mz:is_current", Value: 0}}
		f.repair = fix
		f.Repairable = true
	}
}

// Correction groups approved changes to a single document with their supporting evidence.
type Correction struct {
	// target is the original document to be edited.
	target *record
	// witnesses are supporting documents that Apply must recheck.
	witnesses []*record
	// changes contains the ordered edits for this document.
	changes []Change
	// reasons lists the distinct justifications for the edits.
	reasons []string
	// members collects proposed membership additions before assigning array positions.
	members []int64
}

// Target returns the identifying fields of the source document, not a writable record.
func (c Correction) Target() (id int64, repo, source, path string) {

	return c.target.ID, c.target.Repo, c.target.Source, c.target.Path
}

// Changes returns a copy of the proposed edits in application order.
func (c Correction) Changes() []Change {

	return slices.Clone(c.changes)
}

// Reasons describes the evidence supporting this correction.
func (c Correction) Reasons() []string {

	return slices.Clone(c.reasons)
}

// PlanFixes selects eligible repairs without writing files. An empty check selects both kinds.
func (v *Validation) PlanFixes(check string, fix_controlled bool) []Correction {

	by_id := make(map[int64]*Correction)

	for _, f := range v.findings {
		if !f.Repairable || (check != "" && check != f.Check) {
			continue
		}

		if f.Controlled && !fix_controlled {
			continue
		}

		fix := by_id[f.ID]

		if fix == nil {
			fix = &Correction{target: v.unique[f.ID]}
			by_id[f.ID] = fix
		}

		// Two status findings may describe the same correction.
		for _, edit := range f.repair.changes {
			if !slices.Contains(fix.changes, edit) {
				fix.changes = append(fix.changes, edit)
			}
		}

		fix.members = append(fix.members, f.repair.members...)

		if !slices.Contains(fix.reasons, f.repair.reason) {
			fix.reasons = append(fix.reasons, f.repair.reason)
		}

		witness := f.repair.witness

		if witness != nil && !slices.Contains(fix.witnesses, witness) {
			fix.witnesses = append(fix.witnesses, witness)
		}
	}

	plan := make([]Correction, 0, len(by_id))
	target_ids := maps.Keys(by_id)
	ids := slices.Sorted(target_ids)

	for _, id := range ids {
		fix := by_id[id]
		slices.Sort(fix.members)
		members := slices.Compact(fix.members)
		offset := len(fix.target.BelongsTo)

		for i, member := range members {
			path := fmt.Sprintf("wof:belongsto.%d", offset+i)
			change := Change{Path: path, Value: member}
			fix.changes = append(fix.changes, change)
		}

		plan = append(plan, *fix)
	}

	return plan
}

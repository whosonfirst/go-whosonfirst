package relationships

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func fixture(t *testing.T, repo string, id int, fields string) string {

	t.Helper()
	dir := filepath.Join(repo, "data")
	err := os.MkdirAll(dir, 0755)

	if err != nil {
		t.Fatal(err)
	}

	name := fmt.Sprintf("%d.geojson", id)
	path := filepath.Join(dir, name)
	body := fmt.Sprintf(`{"type":"Feature","id":%d,"properties":{"wof:id":%d, %s},"geometry":null}`+"\n", id, id, fields)
	err = os.WriteFile(path, []byte(body), 0600)

	if err != nil {
		t.Fatal(err)
	}

	return path
}

func contents(t *testing.T, path string) string {

	t.Helper()
	body, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	return string(body)
}

func TestStatusOnly(t *testing.T) {

	repo := t.TempDir()
	path := fixture(t, repo, 10, `"mz:is_current": 1,"wof:superseded_by":[11],"wof:parent_id":12,"wof:hierarchy":[{"venue_id":10,"arcade_id":12}]`)
	witness := fixture(t, repo, 11, `"wof:supersedes":[10]`)
	fixture(t, repo, 12, `"wof:hierarchy":[{"venue_id":12,"arcade_id":12}]`)
	asymmetric := fixture(t, repo, 13, `"mz:is_current":1,"wof:superseded_by":[11]`)
	before := contents(t, path)
	other := contents(t, witness)
	link := contents(t, asymmetric)
	v := inspect(t, repo)
	collisions := v.Report("hierarchy_role_collision")
	asymmetries := v.Report("supersedes_asymmetric")
	link_plan := v.PlanFixes("supersedes_asymmetric", false)

	if len(collisions) != 1 || len(asymmetries) != 1 || len(link_plan) != 0 {
		t.Fatalf("Unexpected findings: %v", v.findings)
	}

	plan := v.PlanFixes("is_current_inconsistent", false)

	if len(plan) != 1 || plan[0].target.ID != 10 {
		t.Fatalf("Unexpected plan: %v", plan)
	}

	if contents(t, path) != before {
		t.Fatal("Planning changed files")
	}

	ctx := t.Context()
	n, err := Apply(ctx, plan)

	if err != nil || n != 1 {
		t.Fatalf("Applied %d: %v", n, err)
	}

	info, err := os.Stat(path)

	if err != nil {
		t.Fatal(err)
	}

	mode := info.Mode()
	expected := strings.Replace(before, `"mz:is_current": 1`, `"mz:is_current": 0`, 1)

	if mode.Perm() != 0600 || contents(t, path) != expected {
		t.Fatal("Changed more than the authorized current flag")
	}

	if contents(t, witness) != other || contents(t, asymmetric) != link {
		t.Fatal("Changed a supporting record")
	}

	rechecked := inspect(t, repo)
	remaining := rechecked.PlanFixes("", false)

	if len(remaining) != 0 {
		t.Fatal("Second run should not write")
	}
}

func TestFilteredSafety(t *testing.T) {

	repo := t.TempDir()
	mirror := t.TempDir()
	const deprecated = `"mz:is_current":1,"edtf:deprecated":"2000-01-01"`
	fixture(t, repo, 1, deprecated+`,"wof:controlled":["mz:is_current"]`)
	fixture(t, repo, 2, deprecated+`,"wof:parent_id":2`)
	fixture(t, repo, 3, deprecated)
	fixture(t, mirror, 3, deprecated)
	fixture(t, repo, 4, `"mz:is_current":1,"wof:superseded_by":[5],"wof:supersedes":[5]`)
	fixture(t, repo, 5, `"wof:superseded_by":[4],"wof:supersedes":[4]`)
	fixture(t, repo, 6, `"mz:is_current":1,"wof:superseded_by":[999]`)
	fixture(t, repo, 7, `"mz:is_current":1,"edtf:deprecated":"9999-01-01"`)
	path := fixture(t, repo, 8, deprecated)
	renamed := filepath.Join(repo, "data", "9.geojson")
	err := os.Rename(path, renamed)

	if err != nil {
		t.Fatal(err)
	}

	v := inspect(t, repo, mirror)
	parents := v.Report("parent_cycle")
	successors := v.Report("supersedes_cycle")
	mismatches := v.Report("id_mismatch")
	ordinary := v.PlanFixes("is_current_inconsistent", false)

	if len(parents) != 1 || len(successors) != 2 || len(mismatches) != 1 || len(ordinary) != 0 {
		t.Fatalf("Safety checks lost: %v", v.findings)
	}

	plan := v.PlanFixes("is_current_inconsistent", true)

	if len(plan) != 1 || plan[0].target.ID != 1 {
		t.Fatal("Controlled authorization must not bypass identity, date or cycle checks")
	}
}

func TestAdditionalSuccessor(t *testing.T) {

	repo := t.TempDir()
	fixture(t, repo, 1, `"mz:is_current":1,"wof:superseded_by":[2]`)
	fixture(t, repo, 2, `"wof:supersedes":[1]`)
	fixture(t, repo, 3, `"wof:supersedes":[1]`)
	v := inspect(t, repo)
	plan := v.PlanFixes("is_current_inconsistent", false)

	if len(plan) != 0 {
		t.Fatal("A one-sided second successor makes the transition ambiguous")
	}
}

func TestChangedFile(t *testing.T) {

	repo := t.TempDir()
	path := fixture(t, repo, 1, `"mz:is_current":1,"edtf:deprecated":"2000-01-01"`)
	v := inspect(t, repo)
	plan := v.PlanFixes("", false)
	fixture(t, repo, 1, `"wof:name":"edited"`)
	ctx := t.Context()
	n, err := Apply(ctx, plan)
	after := contents(t, path)

	if len(plan) != 1 || n != 0 || err == nil || !strings.Contains(after, "edited") {
		t.Fatalf("Expected stale write rejection, got %d, %v", n, err)
	}
}

func TestControlledHierarchyRepair(t *testing.T) {

	repo := t.TempDir()
	fixture(t, repo, 10, `"wof:hierarchy":[{"gallery_id":10,"postalcode_id":554784711}]`)
	path := fixture(t, repo, 20, `"wof:controlled":["wof:hierarchy"],"wof:parent_id":10,"wof:hierarchy":[{"gallery_id":10,"installation_id":20}],"wof:belongsto":["10",99]`)
	before := contents(t, path)
	v := inspect(t, repo)
	stale := v.Report("hierarchy_stale")
	ordinary := v.PlanFixes("", false)

	if len(stale) != 1 || !stale[0].Controlled || !stale[0].Repairable || len(ordinary) != 0 {
		t.Fatalf("Expected a protected repair, got %v", stale)
	}

	plan := v.PlanFixes("hierarchy_stale", true)

	if contents(t, path) != before {
		t.Fatal("Planning changed a controlled property")
	}

	ctx := t.Context()
	n, err := Apply(ctx, plan)

	if err != nil || n != 1 {
		t.Fatalf("Applied %d: %v", n, err)
	}

	expected := strings.Replace(before, `"installation_id":20`, `"installation_id":20,"postalcode_id":554784711`, 1)
	expected = strings.Replace(expected, `["10",99]`, `["10",99,554784711]`, 1)
	rechecked := inspect(t, repo)
	remaining := rechecked.PlanFixes("", true)

	if contents(t, path) != expected || len(remaining) != 0 {
		t.Fatal("Repair should be additive and idempotent")
	}
}

func TestHierarchyBranchSelection(t *testing.T) {

	repo := t.TempDir()
	fixture(t, repo, 1, `"wof:hierarchy":[{"a":1,"b":2,"c":4},{"a":1,"b":3,"c":4}]`)
	fixture(t, repo, 10, `"wof:parent_id":1,"wof:hierarchy":[{"a":1,"b":2},{"a":1,"b":3}],"mz:is_current":1,"edtf:deprecated":"2020-01-01"`)
	fixture(t, repo, 11, `"wof:parent_id":1,"wof:hierarchy":[{"a":1,"b":11}]`)
	fixture(t, repo, 12, `"wof:parent_id":1,"wof:hierarchy":[{"a":1,"b":9}]`)
	fixture(t, repo, 13, `"wof:parent_id":1,"wof:hierarchy":[{"a":1,"b":2}],"wof:controlled":["wof:belongsto"]`)
	v := inspect(t, repo)
	plan := v.PlanFixes("hierarchy_stale", false)
	controlled := v.PlanFixes("hierarchy_stale", true)

	if len(plan) != 1 || plan[0].target.ID != 10 || len(controlled) != 2 || controlled[1].target.ID != 13 {
		t.Fatalf("Unexpected repairs: %v", plan)
	}

	ctx := t.Context()
	n, err := Apply(ctx, plan)

	if n != 1 || err != nil {
		t.Fatalf("Applied %d: %v", n, err)
	}

	rechecked := inspect(t, repo)
	r := rechecked.unique[10]

	if r.Hierarchies[0]["c"] != 4 || r.Hierarchies[1]["c"] != 4 {
		t.Fatalf("Expected both branches to inherit c: %v", r.Hierarchies)
	}

	expected_members := []int64{4}

	if r.IsCurrent != 1 || !slices.Equal(r.BelongsTo, expected_members) {
		t.Fatalf("Expected one new membership and unchanged status: %+v", r.Record)
	}

	fixture(t, repo, 1, `"wof:hierarchy":[]`)
	n, err = Apply(ctx, controlled[1:])

	if err == nil || n != 0 {
		t.Fatal("Accepted a changed parent")
	}
}

func inspect(t *testing.T, repos ...string) *Validation {

	t.Helper()
	opts := Options{UpdateBelongsTo: true}
	ctx := t.Context()
	v, err := Validate(ctx, "repo://", repos, opts)

	if err != nil {
		t.Fatal(err)
	}

	return v
}

func TestSymlinkParentRejected(t *testing.T) {

	repo := t.TempDir()
	outside := t.TempDir()
	sub := filepath.Join(repo, "data", "10")
	err := os.MkdirAll(sub, 0755)

	if err != nil {
		t.Fatal(err)
	}

	body := `{"type":"Feature","id":10,"properties":{"wof:id":10,"edtf:deprecated":"2000-01-01","mz:is_current":1},"geometry":null}`
	target := filepath.Join(sub, "10.geojson")
	err = os.WriteFile(target, []byte(body), 0600)

	if err != nil {
		t.Fatal(err)
	}

	v := inspect(t, repo)
	plan := v.PlanFixes("is_current_inconsistent", false)

	if len(plan) != 1 {
		t.Fatalf("Expected one repairable finding, got %d", len(plan))
	}

	// Swap the parent directory for a symlink outside the repo after validation.
	moved := filepath.Join(outside, "10")
	err = os.Rename(sub, moved)

	if err != nil {
		t.Fatal(err)
	}

	err = os.Symlink(moved, sub)

	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()
	n, err := Apply(ctx, plan)

	if err == nil || n != 0 {
		t.Fatalf("Expected symlink parent escape to be rejected, wrote %d: %v", n, err)
	}
}

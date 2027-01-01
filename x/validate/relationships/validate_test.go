package relationships

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenericPolicies(t *testing.T) {

	repo := t.TempDir()
	fixture(t, repo, 1, `"wof:placetype":"campus","mz:is_current":0,"wof:hierarchy":[{"campus_id":1,"country_id":10}]`)
	fixture(t, repo, 2, `"wof:placetype":"building","wof:parent_id":1,"mz:is_current":1,"wof:hierarchy":[{"campus_id":1}],"wof:controlled":["wof:belongsto"]`)
	fixture(t, repo, 3, `"wof:placetype":"country","wof:parent_id":1`)
	sources := []string{repo}
	ctx := t.Context()
	v, err := Validate(ctx, "repo://", sources, Options{})

	if err != nil {
		t.Fatal(err)
	}

	invalid := v.Report("placetype_invalid")

	if len(invalid) != 1 || invalid[0].ID != 3 || invalid[0].Source != repo {
		t.Fatalf("Unexpected core ancestry findings: %v", invalid)
	}

	inactive := v.Report("active_child_inactive_parent")

	if len(inactive) != 1 || inactive[0].Severity != "warning" {
		t.Fatalf("Expected an inactive parent warning: %v", inactive)
	}

	plan := v.PlanFixes("", false)

	if len(plan) != 1 {
		t.Fatalf("Expected one hierarchy repair, got %d", len(plan))
	}

	changes := plan[0].Changes()

	if len(changes) != 1 || changes[0].Path != "wof:hierarchy.0.country_id" {
		t.Fatalf("Unexpected membership change: %v", changes)
	}
}

func TestOptionalLineage(t *testing.T) {

	repo := t.TempDir()
	fixture(t, repo, 1, `"wof:placetype":"venue","catalog:key":"A:001"`)
	fixture(t, repo, 2, `"wof:placetype":"venue","catalog:key":"A:001"`)
	fixture(t, repo, 3, `"wof:placetype":"venue","catalog:key":"A:002"`)
	sources := []string{repo}
	ctx := t.Context()
	v, err := Validate(ctx, "repo://", sources, Options{})

	if err != nil {
		t.Fatal(err)
	}

	default_findings := v.Report("")

	if len(default_findings) != 0 {
		t.Fatalf("Unexpected default findings: %v", default_findings)
	}

	opts := Options{
		Lineages: map[string]LineageRule{
			"venue": {IdentityProperty: "catalog:key", RequireConnected: true},
		},
	}

	v, err = Validate(ctx, "repo://", sources, opts)

	if err != nil {
		t.Fatal(err)
	}

	findings := v.Report("")

	if len(findings) != 1 || findings[0].Check != "lineage_disconnected" || findings[0].ID != 1 {
		t.Fatalf("Unexpected string identity findings: %v", findings)
	}
}

func TestFilteredRepoURI(t *testing.T) {

	repo := t.TempDir()
	path := fixture(t, repo, 10, `"wof:placetype":"venue","edtf:deprecated":"2000-01-01","mz:is_current":1`)
	dir := filepath.Dir(path)
	renamed := filepath.Join(dir, "99.geojson")
	err := os.Rename(path, renamed)

	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()
	iterator_uri := "repo://?exclude=properties.wof:placetype=building"
	sources := []string{repo}
	v, err := Validate(ctx, iterator_uri, sources, Options{})

	if err != nil {
		t.Fatal(err)
	}

	mismatches := v.Report("id_mismatch")

	if len(mismatches) != 1 || mismatches[0].ID != 10 {
		t.Fatalf("Expected filename id_mismatch with filtered repo:// URI, got %v", mismatches)
	}

	// Verify filtered repo:// URIs never populate writable file paths.
	repo_b := t.TempDir()
	fixture(t, repo_b, 20, `"wof:placetype":"venue","edtf:deprecated":"2000-01-01","mz:is_current":1`)
	sources_b := []string{repo_b}
	v_b, err := Validate(ctx, iterator_uri, sources_b, Options{})

	if err != nil {
		t.Fatal(err)
	}

	plan := v_b.PlanFixes("is_current_inconsistent", false)

	if len(plan) != 1 {
		t.Fatalf("Expected one repairable finding, got %d", len(plan))
	}

	_, err = Apply(ctx, plan)

	if err == nil {
		t.Fatal("Expected Apply to reject a filtered repo:// plan")
	}
}

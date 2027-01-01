package relationships

import (
	"cmp"
	"context"
	"crypto/sha256"
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

type record struct {
	// Record holds the declarations and provenance of one principal document.
	*graph.Record
	// TypeName is the placetype selected by the caller's policy.
	TypeName string
	// LogicalKey identifies a lineage, or is empty for ungrouped documents.
	LogicalKey string
	// FilePath locates a local repair target and is empty for other iterators.
	FilePath string
	// Digest fingerprints the original local bytes to detect intervening edits.
	Digest [sha256.Size]byte
}

// Finding describes a single relationship issue. Repairable does not imply authorization.
type Finding struct {
	// Check is the rule name accepted by Validation.Report.
	Check string `json:"check"`
	// Severity is "error" or "warning", independent of repair eligibility.
	Severity string `json:"severity"`
	// Controlled indicates that wof:controlled protects a relevant property.
	Controlled bool `json:"controlled"`
	// ID is the document's declared wof:id, even if its filename disagrees.
	ID int64 `json:"id"`
	// Repo is the declared wof:repo, not necessarily the source directory.
	Repo string `json:"repo"`
	// Placetype is the configured type value, or empty when absent.
	Placetype string `json:"placetype"`
	// Message explains the discrepancy and the evidence behind it.
	Message string `json:"message"`
	// Repairable indicates that a supported correction has sufficient evidence.
	Repairable bool `json:"repairable"`
	// Source is the iterator input that supplied the document.
	Source string `json:"source"`
	// Path identifies the document within Source as reported by the iterator.
	Path string `json:"path"`
	// repair retains the proposed edit and its evidence outside the public report.
	repair *repair
}

var checks = []string{
	"duplicate_id", "id_mismatch", "missing_parent", "parent_cycle",
	"hierarchy_parent_mismatch", "hierarchy_stale", "hierarchy_role_collision",
	"placetype_unknown", "placetype_invalid", "supersedes_missing", "supersedes_asymmetric",
	"supersedes_cycle", "is_current_inconsistent", "active_child_inactive_parent",
}

// Checks lists the checks available with the configured lineage rules.
func (opts Options) Checks() []string {

	names := slices.Clone(checks)
	var heads, tails, connected bool
	for _, rule := range opts.Lineages {
		heads = heads || rule.SingleHead
		tails = tails || rule.SingleTail
		connected = connected || rule.RequireConnected
	}

	if heads {
		names = append(names, "lineage_multiple_heads")
	}

	if tails {
		names = append(names, "lineage_multiple_tails")
	}

	if connected {
		names = append(names, "lineage_disconnected")
	}

	return names
}

// Validation retains the source evidence for a report and its proposed corrections.
type Validation struct {
	// options holds the resolved policy used for this snapshot.
	options Options
	// documents preserves every principal document, including duplicate IDs.
	documents []*record
	// unique resolves IDs whose copies agree, excluding conflicting declarations.
	unique map[int64]*record
	// blocked marks IDs unsafe to edit or use as supporting evidence.
	blocked map[int64]bool
	// findings holds all results before filtering and sorting.
	findings []Finding
}

func (v *Validation) add(r *record, check, severity, property, message string) *Finding {

	f := Finding{
		Check:      check,
		Severity:   severity,
		ID:         r.ID,
		Repo:       r.Repo,
		Placetype:  r.TypeName,
		Message:    message,
		Source:     r.Source,
		Path:       r.Path,
		Controlled: property != "" && slices.Contains(r.Controlled, property),
	}

	v.findings = append(v.findings, f)
	return &v.findings[len(v.findings)-1]
}

// Validate loads principal records from all sources before checking their relationships.
func Validate(ctx context.Context, iterator_uri string, sources []string, opts Options) (*Validation, error) {

	if len(sources) == 0 {
		return nil, fmt.Errorf("Missing iterator sources")
	}

	err := opts.prepare()

	if err != nil {
		return nil, err
	}

	v := &Validation{
		options: opts,
		unique:  make(map[int64]*record),
		blocked: make(map[int64]bool),
	}

	parsed_uri, err := url.Parse(iterator_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse iterator URI %q, %w", iterator_uri, err)
	}

	local := parsed_uri.Scheme == "repo"
	writable := local && parsed_uri.RawQuery == ""

	g, err := graph.Load(ctx, iterator_uri, sources, func(doc *graph.Record, body []byte) error {

		return v.addDocument(doc, body, local, writable)
	})

	if err != nil {
		return nil, fmt.Errorf("Failed to load relationship graph, %w", err)
	}

	v.checkDuplicates()

	parent_cycles := g.ParentCycles()
	v.checkCycles("parent_cycle", parent_cycles)

	supersession_cycles := g.SupersessionCycles()
	v.checkCycles("supersedes_cycle", supersession_cycles)

	for _, r := range v.documents {
		err = ctx.Err()

		if err != nil {
			return nil, err
		}

		v.checkRecord(r, g)
	}

	if len(opts.Lineages) > 0 {
		v.checkLineages()
	}

	v.markStatusRepairs()
	return v, ctx.Err()
}

func (v *Validation) addDocument(doc *graph.Record, body []byte, local bool, writable bool) error {

	pt := doc.Placetype

	if v.options.PlacetypeProperty != "wof:placetype" {
		value := gjson.GetBytes(body, "properties."+v.options.PlacetypeProperty)
		pt = value.String()
	}

	r := &record{
		Record:     doc,
		TypeName:   pt,
		LogicalKey: v.options.logicalKey(pt, body),
	}

	current := gjson.GetBytes(body, "properties.mz:is_current")

	if r.IsCurrent == 1 && current.Raw != "1" {
		v.blocked[r.ID] = true
	}

	if local {
		if !filepath.IsLocal(doc.Path) {
			return fmt.Errorf("Expected a repository-relative path, got %s", doc.Path)
		}

		r.Digest = sha256.Sum256(body)

		// Only unfiltered repo:// runs may populate FilePath for Apply.
		// A query filter can hide duplicates, competing successors, or cycles.
		if writable {
			r.FilePath = filepath.Join(doc.Source, "data", doc.Path)
		}

		id, _, err := uri.ParseURI(doc.Path)

		if err != nil {
			return fmt.Errorf("Failed to parse record path %q, %w", doc.Path, err)
		}

		if id != r.ID {
			v.blocked[id] = true
			v.blocked[r.ID] = true
			msg := fmt.Sprintf("filename %s disagrees with wof:id %d", doc.Path, r.ID)
			v.add(r, "id_mismatch", "error", "", msg)
		}
	}

	if doc.FeatureID != nil && *doc.FeatureID != r.ID {
		v.blocked[*doc.FeatureID] = true
		v.blocked[r.ID] = true
		msg := fmt.Sprintf("%s has top-level id %d but wof:id %d", doc.Path, *doc.FeatureID, r.ID)
		v.add(r, "id_mismatch", "error", "", msg)
	}

	v.documents = append(v.documents, r)
	return nil
}

func (v *Validation) checkDuplicates() {

	conflicts := make(map[int64]bool)

	for _, r := range v.documents {
		first := v.unique[r.ID]

		if first == nil {
			v.unique[r.ID] = r
			continue
		}

		v.blocked[r.ID] = true
		severity := "error"

		if first.Source != r.Source && first.Repo != r.Repo && sameRelationships(first, r) {
			severity = "warning"
		} else {
			conflicts[r.ID] = true
		}

		msg := fmt.Sprintf("duplicate wof:id %d at %s:%s and %s:%s", r.ID, first.Source, first.Path, r.Source, r.Path)
		v.add(r, "duplicate_id", severity, "", msg)
	}

	// Never resolve a conflicting ID by repository order.
	for id := range conflicts {
		delete(v.unique, id)
	}
}

func (v *Validation) checkCycles(check string, groups [][]int64) {

	participants := make(map[int64][]int64)

	for _, group := range groups {
		for _, id := range group {
			v.blocked[id] = true
			participants[id] = group
		}
	}

	for _, r := range v.documents {
		group := participants[r.ID]

		if group != nil {
			msg := fmt.Sprintf("cycle involving IDs %v", group)
			v.add(r, check, "error", "", msg)
		}
	}
}

func sameRelationships(a, b *record) bool {

	return a.SameDeclarations(*b.Record) && a.TypeName == b.TypeName && a.LogicalKey == b.LogicalKey
}

// Count returns the number of principal documents, including duplicates.
func (v *Validation) Count() int {

	return len(v.documents)
}

// Report returns sorted findings for one check, or all checks when check is empty.
func (v *Validation) Report(check string) []Finding {

	out := make([]Finding, 0)

	for _, f := range v.findings {
		if check == "" || check == f.Check {
			out = append(out, f)
		}
	}

	slices.SortFunc(out, func(a, b Finding) int {
		if a.Check != b.Check {
			return strings.Compare(a.Check, b.Check)
		}

		if a.Repo != b.Repo {
			return strings.Compare(a.Repo, b.Repo)
		}

		if a.ID != b.ID {
			return cmp.Compare(a.ID, b.ID)
		}

		return strings.Compare(a.Message, b.Message)
	})
	return out
}

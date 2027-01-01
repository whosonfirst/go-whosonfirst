package parent

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	_ "github.com/whosonfirst/go-whosonfirst/v5/iterate/reader"

	"github.com/aaronland/go-json-query"
	"github.com/paulmach/orb/geojson"
	"github.com/tidwall/gjson"
	go_reader "github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/geometry"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/travel/traveler"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	cli_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

const path_wof_controlled string = "properties.wof:controlled"

// PropagateOptions configures PropagateWithOptions.
type PropagateOptions struct {
	// ParentReader loads the parent record identified by ParentID.
	ParentReader go_reader.Reader
	// ParentID is the Who's On First ID of the parent record to propagate from.
	ParentID int64
	// IteratorURI selects the iterator used to walk Sources.
	IteratorURI string
	// Sources are the iterator source URIs containing the target records (and optionally their descendants).
	Sources []string
	// Exporter prepares modified records before they are written.
	Exporter export.Exporter
	// Writer receives modified records when WriterFunc is nil. The caller is responsible for closing it.
	Writer go_writer.Writer
	// WriterFunc, if non-nil, returns the writer to use for a given record path and original body.
	// When routing across multiple repositories, local-only writers are assumed for now.
	// The caller is responsible for closing any writers returned by WriterFunc.
	WriterFunc func(context.Context, string, []byte) (go_writer.Writer, error)
	// Geometry, if true, propagates the parent record's geometry to the direct target records.
	Geometry bool
	// Controlled, if true, propagates the parent record's wof:controlled property to the direct target records.
	Controlled bool
	// Descendants, if true, propagates updated hierarchies and country down to descendant records in waves.
	Descendants bool
	// DescendantGeometry, if true, also propagates the parent record's geometry down to descendant records.
	// Note that this overwrites each descendant's own shape with the parent's geometry.
	DescendantGeometry bool
	// DescendantControlled, if true, also propagates the parent record's wof:controlled property down to descendant records.
	DescendantControlled bool
	// QuerySet, if non-nil, filters which records in Sources are treated as direct targets in Wave 0.
	// Descendants discovered in later waves are not filtered by QuerySet.
	QuerySet *query.QuerySet
	// DescendantQuerySet, if non-nil, filters which descendant records are updated in Waves 1..N.
	// Note that skipping an intermediate descendant also stops propagation to its children.
	DescendantQuerySet *query.QuerySet
}

// parentState holds the hierarchy and country values inherited by a record's children.
type parentState struct {
	hierarchies []map[string]int64
	country     string
}

// runPropagate parses 'args' using newPropagateFlagSet, builds the reader, exporter and writer(s), and runs
// PropagateWithOptions.
func runPropagate(ctx context.Context, args []string) error {

	fs := newPropagateFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	sources := fs.Args()

	if propagate_verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	if propagate_parent_id <= 0 {
		return fmt.Errorf("-parent-id must be a positive integer")
	}

	if propagate_parent_reader_uri == "" {
		return fmt.Errorf("-parent-reader is required")
	}

	if len(sources) == 0 {
		return fmt.Errorf("At least one iterator source is required")
	}

	ex, err := export.NewExporter(ctx, propagate_exporter_uri)

	if err != nil {
		return fmt.Errorf("Failed to create exporter for '%s', %w", propagate_exporter_uri, err)
	}

	parent_r, err := cli_reader.NewExpandedReader(ctx, propagate_parent_reader_uri)

	if err != nil {
		return fmt.Errorf("Failed to create parent reader for '%s', %w", propagate_parent_reader_uri, err)
	}

	writers := cli_writer.NewWriterSet(propagate_access_token_uri, propagate_pr_owner, propagate_gh_fork)
	wr, wr_fn, err := buildWriter(ctx, writers, propagate_writer_uris)

	if err != nil {
		return fmt.Errorf("Failed to configure writer(s), %w", err)
	}

	iter_uri := cli_reader.IteratorURI(propagate_iterator_uri, propagate_reader_uri)

	opts := &PropagateOptions{
		ParentReader:         parent_r,
		ParentID:             propagate_parent_id,
		IteratorURI:          iter_uri,
		Sources:              sources,
		Exporter:             ex,
		Writer:               wr,
		WriterFunc:           wr_fn,
		Geometry:             propagate_copy_geometry,
		Controlled:           propagate_copy_controlled,
		Descendants:          propagate_descendants,
		DescendantGeometry:   propagate_copy_descendant_geometry,
		DescendantControlled: propagate_copy_descendant_controlled,
	}

	if len(propagate_queries) > 0 {

		qs := &query.QuerySet{
			Queries: propagate_queries,
			Mode:    propagate_query_mode,
		}

		opts.QuerySet = qs
	}

	if len(propagate_descendant_queries) > 0 {

		desc_qs := &query.QuerySet{
			Queries: propagate_descendant_queries,
			Mode:    propagate_descendant_query_mode,
		}

		opts.DescendantQuerySet = desc_qs
	}

	err = PropagateWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	// Writers are only closed on success so that a failure does not open a partial pull request
	return writers.Close(ctx)
}

// buildWriter parses one or more -writer-uri values into either a single writer or a per-record WriterFunc
// backed by writers. Multi-repo routing (templates and repo=URI pairs) assumes local-only writers for now.
func buildWriter(ctx context.Context, writers *cli_writer.WriterSet, raw_uris []string) (go_writer.Writer, func(context.Context, string, []byte) (go_writer.Writer, error), error) {

	if len(raw_uris) == 0 {
		raw_uris = []string{"null://"}
	}

	repo_map := make(map[string]string)
	default_uri := ""

	for _, raw := range raw_uris {

		idx := strings.Index(raw, "=")
		scheme_idx := strings.Index(raw, "://")

		if idx > 0 && (scheme_idx == -1 || idx < scheme_idx) {

			repo_name := raw[:idx]
			writer_uri := raw[idx+1:]

			if writer_uri == "" {
				return nil, nil, fmt.Errorf("Empty writer URI for repo '%s'", repo_name)
			}

			repo_map[repo_name] = writer_uri
			continue
		}

		if default_uri != "" {
			return nil, nil, fmt.Errorf("Only one default or template -writer-uri may be specified")
		}

		default_uri = raw
	}

	if len(repo_map) == 0 && !strings.Contains(default_uri, "{repo}") {

		wr, err := writers.Writer(ctx, default_uri)

		if err != nil {
			return nil, nil, fmt.Errorf("Failed to create writer for '%s', %w", default_uri, err)
		}

		return wr, nil, nil
	}

	wr_fn := func(cb_ctx context.Context, path string, body []byte) (go_writer.Writer, error) {

		repo_name, err := properties.Repo(body)

		if err != nil {
			return nil, fmt.Errorf("Failed to derive wof:repo for '%s', %w", path, err)
		}

		target_uri, has_mapping := repo_map[repo_name]

		if !has_mapping {

			if default_uri == "" {
				return nil, fmt.Errorf("No writer configured for wof:repo '%s' (%s)", repo_name, path)
			}

			if strings.Contains(default_uri, "{repo}") {
				target_uri = strings.ReplaceAll(default_uri, "{repo}", repo_name)
			} else {
				target_uri = default_uri
			}
		}

		wr, err := writers.Writer(cb_ctx, target_uri)

		if err != nil {
			return nil, fmt.Errorf("Failed to create writer for '%s', %w", target_uri, err)
		}

		return wr, nil
	}

	return nil, wr_fn, nil
}

// controlledProperties returns the strings in properties.wof:controlled and whether the property exists.
func controlledProperties(body []byte) ([]string, bool) {

	rsp := gjson.GetBytes(body, path_wof_controlled)

	if !rsp.Exists() {
		return nil, false
	}

	items := make([]string, 0)

	for _, r := range rsp.Array() {
		items = append(items, r.String())
	}

	return items, true
}

// PropagateWithOptions loads opts.ParentID from opts.ParentReader, propagates parent ID, hierarchy, country and
// optionally geometry and wof:controlled to each non-alternate record in opts.Sources, and (if opts.Descendants is
// true) continues propagating hierarchy, country and optionally geometry and wof:controlled down to descendants
// using traveler.BelongsToTraveler in waves.
func PropagateWithOptions(ctx context.Context, opts *PropagateOptions) error {

	if opts.ParentReader == nil {
		return fmt.Errorf("ParentReader is required")
	}

	if opts.ParentID <= 0 {
		return fmt.Errorf("ParentID must be a positive integer")
	}

	if opts.Exporter == nil {
		return fmt.Errorf("Exporter is required")
	}

	if opts.Writer == nil && opts.WriterFunc == nil {
		return fmt.Errorf("Writer or WriterFunc is required")
	}

	parent_body, err := wof_reader.LoadBytes(ctx, opts.ParentReader, opts.ParentID)

	if err != nil {
		return fmt.Errorf("Failed to load parent record %d, %w", opts.ParentID, err)
	}

	parent_hiers := properties.Hierarchies(parent_body)
	parent_country := properties.Country(parent_body)

	var parent_geom *geojson.Geometry
	var direct_geom *geojson.Geometry
	var descendant_geom *geojson.Geometry

	if opts.Geometry || opts.DescendantGeometry {

		g, geom_err := geometry.Geometry(parent_body)

		if geom_err != nil {
			return fmt.Errorf("Failed to derive geometry for parent record %d, %w", opts.ParentID, geom_err)
		}

		parent_geom = g
	}

	if opts.Geometry {
		direct_geom = parent_geom
	}

	if opts.DescendantGeometry {
		descendant_geom = parent_geom
	}

	var parent_controlled []string
	has_parent_controlled := false
	var direct_controlled []string
	set_direct_controlled := false
	var descendant_controlled []string
	set_descendant_controlled := false

	if opts.Controlled || opts.DescendantControlled {
		parent_controlled, has_parent_controlled = controlledProperties(parent_body)
	}

	if opts.Controlled && has_parent_controlled {
		direct_controlled = parent_controlled
		set_direct_controlled = true
	}

	if opts.DescendantControlled && has_parent_controlled {
		descendant_controlled = parent_controlled
		set_descendant_controlled = true
	}

	root_state := parentState{
		hierarchies: parent_hiers,
		country:     parent_country,
	}

	mu := new(sync.Mutex)
	visited := make(map[int64]bool)
	states := make(map[int64]parentState)
	frontier := make([]int64, 0)

	visited[opts.ParentID] = true

	// Wave 0: update the direct target records found in opts.Sources.
	iter, err := iterate.NewIterator(ctx, opts.IteratorURI)

	if err != nil {
		return fmt.Errorf("Failed to create iterator for '%s', %w", opts.IteratorURI, err)
	}

	for rec, iter_err := range iter.Iterate(ctx, opts.Sources...) {

		if iter_err != nil {
			iter.Close()
			return fmt.Errorf("Iterator returned an error, %w", iter_err)
		}

		is_alt, alt_err := uri.IsAltFile(rec.Path)

		if alt_err == nil && is_alt {
			rec.Body.Close()
			continue
		}

		body, read_err := rec.ReadAllAndClose()

		if read_err != nil {
			iter.Close()
			return fmt.Errorf("Failed to read '%s', %w", rec.Path, read_err)
		}

		if alt_err != nil {

			label, label_err := properties.AltLabel(body)

			if label_err != nil {
				iter.Close()
				return fmt.Errorf("Failed to check alt label for '%s', %w", rec.Path, label_err)
			}

			if label != "" {
				continue
			}
		}

		id, id_err := properties.Id(body)

		if id_err != nil {
			iter.Close()
			return fmt.Errorf("Failed to derive ID for '%s', %w", rec.Path, id_err)
		}

		if id == opts.ParentID {
			continue
		}

		if opts.QuerySet != nil {

			matches, match_err := query.Matches(ctx, opts.QuerySet, body)

			if match_err != nil {
				iter.Close()
				return fmt.Errorf("Failed to evaluate query against '%s', %w", rec.Path, match_err)
			}

			if !matches {
				continue
			}
		}

		new_state, apply_err := applyPropagation(ctx, opts, rec.Path, body, opts.ParentID, root_state, true, direct_geom, set_direct_controlled, direct_controlled)

		if apply_err != nil {
			iter.Close()
			return apply_err
		}

		mu.Lock()
		visited[id] = true
		states[id] = new_state
		frontier = append(frontier, id)
		mu.Unlock()
	}

	err = iter.Close()

	if err != nil {
		return fmt.Errorf("Failed to close iterator, %w", err)
	}

	if !opts.Descendants {
		return nil
	}

	// Waves 1..N: propagate hierarchy, country and optional descendant fields down via BelongsToTraveler.
	for len(frontier) > 0 {

		next_frontier := make([]int64, 0)

		t := traveler.BelongsToTraveler{
			IteratorURI:    opts.IteratorURI,
			BelongsTo:      frontier,
			Once:           true,
			MatchParentID:  true,
			MatchHierarchy: true,
			PathCallback: func(cb_ctx context.Context, path string, body []byte, matched_id int64) error {

				id, id_err := properties.Id(body)

				if id_err != nil {
					return fmt.Errorf("Failed to derive ID for '%s', %w", path, id_err)
				}

				mu.Lock()
				already_visited := visited[id]
				mu.Unlock()

				if already_visited {
					return nil
				}

				rec_parent_id, pid_err := properties.ParentId(body)

				if pid_err != nil {
					return fmt.Errorf("Failed to derive parent ID for '%s', %w", path, pid_err)
				}

				mu.Lock()
				state, has_state := states[rec_parent_id]

				if !has_state {
					state, has_state = states[matched_id]
				}
				mu.Unlock()

				if !has_state {
					return nil
				}

				if opts.DescendantQuerySet != nil {

					matches, match_err := query.Matches(cb_ctx, opts.DescendantQuerySet, body)

					if match_err != nil {
						return fmt.Errorf("Failed to evaluate descendant query against '%s', %w", path, match_err)
					}

					if !matches {
						return nil
					}
				}

				// For descendants, keep their own wof:parent_id. Geometry and wof:controlled are only copied when explicitly requested.
				new_state, apply_err := applyPropagation(cb_ctx, opts, path, body, -1, state, false, descendant_geom, set_descendant_controlled, descendant_controlled)

				if apply_err != nil {
					return apply_err
				}

				mu.Lock()
				visited[id] = true
				states[id] = new_state
				next_frontier = append(next_frontier, id)
				mu.Unlock()

				return nil
			},
		}

		err = t.Travel(ctx, opts.Sources...)

		if err != nil {
			return fmt.Errorf("Failed to propagate to descendants, %w", err)
		}

		frontier = next_frontier
	}

	return nil
}

// applyPropagation updates a single record if any propagated field differs, exports and writes it, and returns
// the resulting parentState for its own children.
func applyPropagation(ctx context.Context, opts *PropagateOptions, path string, body []byte, assign_parent_id int64, p_state parentState, set_parent_id bool, geom *geojson.Geometry, set_controlled bool, controlled []string) (parentState, error) {

	logger := slog.Default()
	logger = logger.With("path", path)

	id, err := properties.Id(body)

	if err != nil {
		return parentState{}, fmt.Errorf("Failed to derive ID for '%s', %w", path, err)
	}

	placetype, err := properties.Placetype(body)

	if err != nil {
		return parentState{}, fmt.Errorf("Failed to derive placetype for '%s', %w", path, err)
	}

	child_hiers := deriveChildHierarchies(p_state.hierarchies, placetype, id)

	updates := map[string]any{
		properties.PATH_WOF_HIERARCHY: child_hiers,
	}

	if set_parent_id {
		updates[properties.PATH_WOF_PARENTID] = assign_parent_id
	}

	if p_state.country != "" && p_state.country != "XX" {
		updates[properties.PATH_WOF_COUNTRY] = p_state.country
	}

	if geom != nil {
		updates[properties.PATH_GEOMETRY] = geom
	}

	if set_controlled {
		updates[path_wof_controlled] = controlled
	}

	has_changes, new_body, err := export.AssignPropertiesIfChanged(ctx, body, updates)

	if err != nil {
		return parentState{}, fmt.Errorf("Failed to assign properties for '%s', %w", path, err)
	}

	if !has_changes {

		logger.Debug("No changes after propagation")

		current_state := parentState{
			hierarchies: properties.Hierarchies(body),
			country:     properties.Country(body),
		}

		return current_state, nil
	}

	_, exported_body, err := export.ExportEdited(ctx, opts.Exporter, body, new_body)

	if err != nil {
		return parentState{}, fmt.Errorf("Failed to export updated record for '%s', %w", path, err)
	}

	wr := opts.Writer

	if opts.WriterFunc != nil {

		resolved_wr, wr_err := opts.WriterFunc(ctx, path, body)

		if wr_err != nil {
			return parentState{}, fmt.Errorf("Failed to resolve writer for '%s', %w", path, wr_err)
		}

		wr = resolved_wr
	}

	err = cli_writer.SetOriginal(ctx, wr, body)

	if err != nil {
		return parentState{}, fmt.Errorf("Failed to prepare writer for '%s', %w", path, err)
	}

	_, err = wof_writer.WriteBytes(ctx, wr, exported_body)

	if err != nil {
		return parentState{}, fmt.Errorf("Failed to write updated record for '%s', %w", path, err)
	}

	logger.Info("Propagated record", "id", id)

	updated_state := parentState{
		hierarchies: properties.Hierarchies(exported_body),
		country:     properties.Country(exported_body),
	}

	return updated_state, nil
}

// deriveChildHierarchies clones each map in parent_hiers and adds "{placetype}_id": child_id.
func deriveChildHierarchies(parent_hiers []map[string]int64, child_placetype string, child_id int64) []map[string]int64 {

	pt_key := fmt.Sprintf("%s_id", child_placetype)
	result := make([]map[string]int64, 0, len(parent_hiers))

	for _, h := range parent_hiers {

		copy_h := make(map[string]int64, len(h)+1)

		for k, v := range h {
			copy_h[k] = v
		}

		copy_h[pt_key] = child_id
		result = append(result, copy_h)
	}

	if len(result) == 0 {

		copy_h := map[string]int64{
			pt_key: child_id,
		}

		result = append(result, copy_h)
	}

	return result
}

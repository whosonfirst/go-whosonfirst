package travel

import (
	"context"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/travel/traveler"
)

// runBelongsTo reports the records in the sources named by the remaining arguments whose wof:belongsto
// values include one of the -belongs-to IDs.
func runBelongsTo(ctx context.Context, args []string) error {

	fs := newFlagSet("belongsto", "Finds records with matching wof:belongsto values and reports the results.", "[options] path(N) path(N)")

	var belongs_to multi.MultiInt64
	fs.Var(&belongs_to, "belongs-to", "One or more Who's On First IDs that records should belong to.")

	var include_placetype multi.MultiString
	fs.Var(&include_placetype, "include-placetype", "Only report records with one of these placetypes.")

	var exclude_placetype multi.MultiString
	fs.Var(&exclude_placetype, "exclude-placetype", "Don't report records with any of these placetypes.")

	mode := fs.String("mode", "repo://", "A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI.")

	as_json := fs.Bool("json", false, "Emit results formatted as JSON.")
	as_markdown := fs.Bool("markdown", false, "Emit results formatted as Markdown.")
	as_ids := fs.Bool("ids", false, "Emit results as a line-separated list of IDs.")

	csv_header := fs.Bool("csv-header", false, "Include a header row in CSV output (the default format).")
	sort_rs := fs.Bool("sort", false, "Sort results by placetype and then by label.")

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	rs, err := NewBelongsToResultSet()

	if err != nil {
		return err
	}

	// we should make this a canned TravelFunc once we figure out
	// what the method signature looks like... (20180314/thisisaaronland)

	filter_cb := func(ctx context.Context, f []byte, belongsto_id int64) error {

		pt, err := properties.Placetype(f)

		if err != nil {
			return fmt.Errorf("Failed to derive placetype, %w", err)
		}

		if len(include_placetype) > 0 && !include_placetype.Contains(pt) {
			return nil
		}

		if len(exclude_placetype) > 0 && exclude_placetype.Contains(pt) {
			return nil
		}

		id, err := properties.Id(f)

		if err != nil {
			return fmt.Errorf("Failed to derive ID, %w", err)
		}

		name, err := properties.Name(f)

		if err != nil {
			return fmt.Errorf("Failed to derive name, %w", err)
		}

		parent_id, err := properties.ParentId(f)

		if err != nil {
			return fmt.Errorf("Failed to derive parent ID, %w", err)
		}

		r := &BelongsToResult{
			BelongsToId: belongsto_id,
			Id:          id,
			ParentId:    parent_id,
			Placetype:   pt,
			Label:       name, // whosonfirst.LabelOrDerived(f),
		}

		return rs.AddResult(r)
	}

	t, err := traveler.NewDefaultBelongsToTraveler()

	if err != nil {
		return err
	}

	t.IteratorURI = *mode
	t.BelongsTo = belongs_to
	t.Callback = filter_cb

	err = t.Travel(ctx, fs.Args()...)

	if err != nil {
		return err
	}

	if *sort_rs {
		rs.Sort()
	}

	switch {
	case *as_ids:

		for _, r := range rs.Results() {
			fmt.Println(r.Id)
		}

		return nil

	case *as_json:
		return rs.AsJSON(os.Stdout)
	case *as_markdown:
		return rs.AsMarkdown(os.Stdout)
	default:
		return rs.AsCSV(os.Stdout, *csv_header)
	}
}

package travel

import (
	"bufio"
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/travel"
)

// runID follows the selected relationships from each ID named in the remaining arguments (or STDIN).
func runID(ctx context.Context, args []string) error {

	fs := newFlagSet("id", "Follows selected record relationships from Who's On First IDs.", "[options] id(N) id(N)")

	var sources multi.MultiString
	fs.Var(&sources, "source", "(Required) One or more valid whosonfirst/go-reader URIs to use to read WOF ID data, which may or may not be part of the sources to graph. This is work in progress.")

	parent_id := fs.Bool("parent", false, "Travel the parent ID of each ID specified.")
	supersedes := fs.Bool("supersedes", false, "Travel records that are superseded by each ID specified.")
	superseded_by := fs.Bool("superseded-by", false, "Travel records that supersede each ID specified.")
	hierarchies := fs.Bool("hierarchies", false, "Travel the hierarchies for each ID specified.")
	singleton := fs.Bool("singleton", true, "Only travel each record once.")
	timings := fs.Bool("timings", false, "Display timing information")

	ids := fs.Bool("ids", false, "Emit results as a line-separated list of IDs (traveled).")
	as_markdown := fs.Bool("markdown", false, "Emit results formatted as Markdown.")
	as_csv := fs.Bool("csv", false, "Emit results formatted as a comma-separated values.")

	from_stdin := fs.Bool("stdin", false, "Read IDs to travel from STDIN")

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if len(sources) == 0 {
		return fmt.Errorf("At least one -source reader URI is required")
	}

	to_travel := fs.Args()

	if *from_stdin {

		scanner := bufio.NewScanner(os.Stdin)

		for scanner.Scan() {
			to_travel = append(to_travel, scanner.Text())
		}

		err := scanner.Err()

		if err != nil {
			return fmt.Errorf("Failed to read input from STDIN, %w", err)
		}
	}

	r, err := reader.NewMultiReaderFromURIs(ctx, sources...)

	if err != nil {
		return err
	}

	opts, err := travel.DefaultTravelOptions()

	if err != nil {
		return err
	}

	opts.Reader = r

	opts.Singleton = *singleton
	opts.ParentID = *parent_id
	opts.Hierarchy = *hierarchies
	opts.Supersedes = *supersedes
	opts.SupersededBy = *superseded_by
	opts.Timings = *timings

	// please move these in to travel.go or equivalent...
	// (20180815/thisisaaronland)

	if *ids {

		opts.Callback = func(ctx context.Context, f []byte, step int64) error {

			id, err := properties.Id(f)

			if err != nil {
				return fmt.Errorf("Failed to derive ID, %w", err)
			}

			fmt.Println(id)
			return nil
		}
	}

	if *as_markdown {

		opts.Callback = func(ctx context.Context, f []byte, step int64) error {

			if step == 1 {

				fmt.Println("| step | id | label |")
				fmt.Println("| --- | --- | --- |")
			}

			id, err := properties.Id(f)

			if err != nil {
				return fmt.Errorf("Failed to derive ID, %w", err)
			}

			label, err := properties.Name(f)

			if err != nil {
				return fmt.Errorf("Failed to derive name, %w", err)
			}

			fmt.Printf("| %d | %d | %s |\n", step, id, label)
			return nil
		}
	}

	if *as_csv {

		wr := csv.NewWriter(os.Stdout)

		// The traveler invokes the callback from multiple Go routines
		var mu sync.Mutex

		opts.Callback = func(ctx context.Context, f []byte, step int64) error {

			mu.Lock()
			defer mu.Unlock()

			if step == 1 {

				out := []string{
					"step",
					"id",
					"label",
					"inception",
					"cessation",
					"parent",
					"supersedes",
					"superseded_by",
				}

				err := wr.Write(out)

				if err != nil {
					return err
				}
			}

			id, err := properties.Id(f)

			if err != nil {
				return fmt.Errorf("Failed to derive ID, %w", err)
			}

			label, err := properties.Name(f)

			if err != nil {
				return fmt.Errorf("Failed to derive name, %w", err)
			}

			parent_id, err := properties.ParentId(f)

			if err != nil {
				return fmt.Errorf("Failed to derive parent ID, %w", err)
			}

			inception := properties.Inception(f)
			cessation := properties.Cessation(f)

			supersedes := properties.Supersedes(f)
			supersedes_str := make([]string, len(supersedes))

			for idx, id := range supersedes {
				supersedes_str[idx] = strconv.FormatInt(id, 10)
			}

			superseded_by := properties.SupersededBy(f)
			superseded_by_str := make([]string, len(superseded_by))

			for idx, id := range superseded_by {
				superseded_by_str[idx] = strconv.FormatInt(id, 10)
			}

			out := []string{
				strconv.FormatInt(step, 10),
				strconv.FormatInt(id, 10),
				label,
				inception,
				cessation,
				strconv.FormatInt(parent_id, 10),
				strings.Join(supersedes_str, ","),
				strings.Join(superseded_by_str, ","),
			}

			err = wr.Write(out)

			if err != nil {
				return err
			}

			wr.Flush()
			return wr.Error()
		}
	}

	tr, err := travel.NewTraveler(opts)

	if err != nil {
		return err
	}

	for _, str_id := range to_travel {

		id, err := strconv.ParseInt(str_id, 10, 64)

		if err != nil {
			return fmt.Errorf("Invalid ID '%s', %w", str_id, err)
		}

		f, err := wof_reader.LoadBytes(ctx, r, id)

		if err != nil {
			return fmt.Errorf("Failed to load record %d, %w", id, err)
		}

		err = tr.TravelFeature(ctx, f)

		if err != nil {
			return fmt.Errorf("Failed to travel record %d, %w", id, err)
		}
	}

	return nil
}

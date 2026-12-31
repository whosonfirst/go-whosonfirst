package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
)

func main() {

	iterator_uri := flag.String("iterator-uri", "directory://", "")
	iterator_source := flag.String("iterator-source", "/usr/local/whosonfirst/whosonfirst-placetypes/placetypes", "")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Compiles individual placetype definitions into a single specification.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	ctx := context.Background()

	spec, err := compileSpec(ctx, *iterator_uri, *iterator_source)

	if err != nil {
		log.Fatal(err)
	}

	err = json.MarshalWrite(os.Stdout, spec, json.Deterministic(true))
	os.Stdout.WriteString("\n")

	if err != nil {
		log.Fatalf("Failed to encode spec, %v", err)
	}
}

// compileSpec reads the ".json" placetype definitions from iterator_source and returns them keyed by ID,
// with parent names replaced by parent IDs. It returns an error if a parent is unknown.
func compileSpec(ctx context.Context, iterator_uri string, iterator_source string) (spec map[string]*placetypes.WOFPlacetype, err error) {

	parent_map := new(sync.Map)

	wof_placetypes := make([]*placetypes.WOFPlacetypeRecord, 0)

	iter, err := iterate.NewIterator(ctx, iterator_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to create iterator, %w", err)
	}

	defer func() {

		close_err := iter.Close()

		if close_err != nil {
			close_err = fmt.Errorf("Failed to close placetype iterator, %w", close_err)
			err = errors.Join(err, close_err)
		}
	}()

	records := iter.Iterate(ctx, iterator_source)

	for rec, err := range records {

		if err != nil {
			return nil, fmt.Errorf("Iterator yielded error, %w", err)
		}

		ext := filepath.Ext(rec.Path)

		if ext != ".json" {
			err = rec.Body.Close()

			if err != nil {
				return nil, fmt.Errorf("Failed to close %s, %w", rec.Path, err)
			}

			continue
		}

		body, err := rec.ReadAllAndClose()

		if err != nil {
			return nil, fmt.Errorf("Failed to read %s, %w", rec.Path, err)
		}

		pt := new(placetypes.WOFPlacetypeRecord)
		err = json.Unmarshal(body, pt)

		if err != nil {
			return nil, fmt.Errorf("Failed to decode %s, %w", rec.Path, err)
		}

		parent_map.Store(pt.Name, pt.Id)

		wof_placetypes = append(wof_placetypes, pt)
	}

	spec = make(map[string]*placetypes.WOFPlacetype)

	for _, pt := range wof_placetypes {

		// Legacy stuff, oh well...
		str_id := strconv.FormatInt(pt.Id, 10)

		parents := pt.Parent
		parent_ids := make([]int64, len(parents))

		for idx, p := range parents {

			p_id, ok := parent_map.Load(p)

			if !ok {
				return nil, fmt.Errorf("Unable to derive parent ID for %s", p)
			}

			parent_ids[idx] = p_id.(int64)
		}

		spec[str_id] = &placetypes.WOFPlacetype{
			Id:           pt.Id,
			Role:         pt.Role,
			Name:         pt.Name,
			Parent:       parent_ids,
			Concordances: pt.Concordances,
		}
	}

	return spec, nil
}

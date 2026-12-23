package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json/v2"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/travel/traveler"
)

// please move all the BelongsToResult and BelongsToResultSet stuff
// in to a proper re-usable package (20180814/thisisaaronland)

// BelongsToResultSet is a collection of BelongsToResult records. AddResult is safe for concurrent use.
type BelongsToResultSet struct {
	// results are the collected results.
	results []*BelongsToResult
	// mu guards appends to results in AddResult.
	mu *sync.RWMutex
}

// NewBelongsToResultSet returns a new, empty BelongsToResultSet. The returned error is always nil.
func NewBelongsToResultSet() (*BelongsToResultSet, error) {

	results := make([]*BelongsToResult, 0)
	mu := new(sync.RWMutex)

	rs := BelongsToResultSet{
		results: results,
		mu:      mu,
	}

	return &rs, nil
}

// AddResult appends r to the result set. The returned error is always nil.
func (rs *BelongsToResultSet) AddResult(r *BelongsToResult) error {

	rs.mu.Lock()
	defer rs.mu.Unlock()

	rs.results = append(rs.results, r)
	return nil
}

// Results returns the results in the set, in their current order. It does not acquire the set's lock.
func (rs *BelongsToResultSet) Results() []*BelongsToResult {

	return rs.results
}

// Sort orders the results in place by placetype and then by label.
func (rs *BelongsToResultSet) Sort() {

	sort.Slice(rs.results, func(i, j int) bool {

		str_i := rs.results[i].Placetype
		str_j := rs.results[j].Placetype

		switch strings.Compare(str_i, str_j) {
		case -1:
			return true
		case 1:
			return false
		}

		return rs.results[i].Label < rs.results[j].Label
	})
}

// AsJSON writes the results to wr as a JSON array.
func (rs *BelongsToResultSet) AsJSON(wr io.Writer) error {

	b, err := json.Marshal(rs.Results(), json.Deterministic(true))

	if err != nil {
		return err
	}

	br := bytes.NewReader(b)
	_, err = io.Copy(wr, br)

	if err != nil {
		return err
	}

	return nil
}

// AsMarkdown writes the results to wr as a Markdown table, preceded by a header row.
func (rs *BelongsToResultSet) AsMarkdown(wr io.Writer) error {

	for i, r := range rs.Results() {

		if i == 0 {

			head, _ := r.ToCSVHeader()

			for _, col := range head {
				wr.Write(fmt.Appendf(nil, "| %s ", col))
			}

			wr.Write([]byte("|\n"))

			for range head {
				wr.Write([]byte("| --- "))
			}

			wr.Write([]byte("|\n"))
		}

		out, _ := r.ToCSVRow()

		for _, col := range out {
			wr.Write(fmt.Appendf(nil, "| %s ", col))
		}

		wr.Write([]byte("|\n"))
	}

	return nil
}

// AsCSV writes the results to wr as CSV, preceded by a header row if header is true.
func (rs *BelongsToResultSet) AsCSV(wr io.Writer, header bool) error {

	csv_wr := csv.NewWriter(wr)

	for i, r := range rs.Results() {

		if i == 0 && header {

			head, _ := r.ToCSVHeader()
			err := csv_wr.Write(head)

			if err != nil {
				return err
			}

		}

		out, _ := r.ToCSVRow()
		err := csv_wr.Write(out)

		if err != nil {
			return err
		}
	}

	csv_wr.Flush()

	return nil
}

// BelongsToResult is a single record found to belong to the record identified by BelongsToId.
type BelongsToResult struct {
	// BelongsToId is the ID of the record that was travelled from.
	BelongsToId int64 `json:"belongs_to"`
	// Id is the ID of the matching record.
	Id int64 `json:"id"`
	// ParentId is the parent ID of the matching record.
	ParentId int64 `json:"parent_id"`
	// Placetype is the placetype of the matching record.
	Placetype string `json:"placetype"`
	// Label is the name of the matching record.
	Label string `json:"label"`
}

// ToCSVHeader returns the column names matching the rows returned by ToCSVRow. The returned error is always nil.
func (r *BelongsToResult) ToCSVHeader() ([]string, error) {

	head := []string{
		"belongs_to",
		"id",
		"parent_id",
		"placetype",
		"label",
	}

	return head, nil
}

// ToCSVRow returns r as a row of CSV column values. The returned error is always nil.
func (r *BelongsToResult) ToCSVRow() ([]string, error) {

	out := []string{
		strconv.FormatInt(r.BelongsToId, 10),
		strconv.FormatInt(r.Id, 10),
		strconv.FormatInt(r.ParentId, 10),
		r.Placetype,
		r.Label,
	}

	return out, nil
}

func main() {

	var belongs_to multi.MultiInt64
	flag.Var(&belongs_to, "belongs-to", "...")

	var include_placetype multi.MultiString
	flag.Var(&include_placetype, "include-placetype", "...")

	var exclude_placetype multi.MultiString
	flag.Var(&exclude_placetype, "exclude-placetype", "...")

	mode := flag.String("mode", "repo://", "...")

	as_json := flag.Bool("json", false, "...")
	as_markdown := flag.Bool("markdown", false, "...")
	as_ids := flag.Bool("ids", false, "...")

	csv_header := flag.Bool("csv-header", false, "...")
	sort_rs := flag.Bool("sort", false, "...")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Finds records with matching wof:belongsto values and reports the results.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	ctx := context.Background()

	rs, err := NewBelongsToResultSet()

	if err != nil {
		log.Fatal(err)
	}

	cb := func(r *BelongsToResult) error {
		return rs.AddResult(r)
	}

	// we should make this a canned TravelFunc once we figure out
	// what the method signature looks like... (20180314/thisisaaronland)

	filter_cb := func(ctx context.Context, f []byte, belongsto_id int64) error {

		pt, err := properties.Placetype(f)

		if err != nil {
			return fmt.Errorf("Faild to derive placetype, %w", err)
		}

		if len(include_placetype) > 0 {

			if !include_placetype.Contains(pt) {
				return nil
			}
		}

		if len(exclude_placetype) > 0 {

			if exclude_placetype.Contains(pt) {
				return nil
			}
		}

		id, err := properties.Id(f)

		if err != nil {
			return fmt.Errorf("Faild to derive ID, %w", err)
		}

		name, err := properties.Name(f)

		if err != nil {
			return fmt.Errorf("Faild to derive name, %w", err)
		}

		parent_id, err := properties.ParentId(f)

		if err != nil {
			return fmt.Errorf("Faild to derive parent ID, %w", err)
		}

		r := BelongsToResult{
			BelongsToId: belongsto_id,
			Id:          id,
			ParentId:    parent_id,
			Placetype:   pt,
			Label:       name, // whosonfirst.LabelOrDerived(f),
		}

		return cb(&r)
	}

	t, err := traveler.NewDefaultBelongsToTraveler()
	t.IteratorURI = *mode
	t.BelongsTo = belongs_to
	t.Callback = filter_cb

	paths := flag.Args()
	err = t.Travel(ctx, paths...)

	if err != nil {
		log.Fatal(err)
	}

	if *sort_rs {
		rs.Sort()
	}

	if *as_ids {

		for _, r := range rs.Results() {
			fmt.Println(r.Id)
		}

	} else if *as_json {

		err := rs.AsJSON(os.Stdout)

		if err != nil {
			log.Fatal(err)
		}

	} else if *as_markdown {

		err := rs.AsMarkdown(os.Stdout)

		if err != nil {
			log.Fatal(err)
		}

	} else {

		err := rs.AsCSV(os.Stdout, *csv_header)

		if err != nil {
			log.Fatal(err)
		}

	}
}

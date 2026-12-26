package travel

import (
	"bytes"
	"encoding/csv"
	"encoding/json/v2"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"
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

	return csv_wr.Error()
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

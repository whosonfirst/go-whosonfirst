package opensearch

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"math"
	"net/url"
	"strings"
	"time"

	_ "github.com/whosonfirst/go-reader-findingaid/v2"
	_ "github.com/whosonfirst/go-reader-github/v2"

	"github.com/aaronland/go-pagination"
	"github.com/aaronland/go-pagination/countable"
	"github.com/aaronland/go-pagination/cursor"
	opensearchapi "github.com/opensearch-project/opensearch-go/v4/opensearchapi"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-cache"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/database/opensearch/client"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_spr "github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// scroll_duration is how long OpenSearch is asked to keep a scroll (cursor) context alive.
const scroll_duration time.Duration = 5 * time.Minute

// scroll_trigger is the number of matching records at or above which results are paginated using a scroll (cursor).
const scroll_trigger int64 = 10000

// OpenSearchSpelunker implements the `spelunker.Spelunker` interface for Who's On First records stored in an OpenSearch index.
type OpenSearchSpelunker struct {
	// Spelunker is the embedded interface that `OpenSearchSpelunker` satisfies; it is not assigned.
	spelunker.Spelunker
	// client is the OpenSearch API client.
	client *opensearchapi.Client
	// index is the name of the OpenSearch index to query.
	index string
	// reader is the optional reader for "source" Who's On First documents; if nil one is derived from each record's repository.
	reader reader.Reader
	// cache is the optional cache for documents retrieved from a reader.
	cache cache.Cache
}

func init() {
	ctx := context.Background()
	spelunker.RegisterSpelunker(ctx, "opensearch", NewOpenSearchSpelunker)
}

// NewOpenSearchSpelunker returns an implementation of the `spelunker.Spelunker` interface for Who's On First records stored in an OpenSearch index
// derived from 'uri' which is expected to take the form of:
//
//	opensearch://?{QUERY_PARAMETERS}
//
// Where {QUERY_PARAMETERS} may be one or more of the following:
//   - `client-uri={STRING}`. Required. A `database/opensearch/client` URI, in the form of
//     "opensearch://{HOST}:{PORT}/{INDEX}", for connecting to OpenSearch. The path component names the index and is required.
//   - `reader-uri={STRING}`. Optional. A valid "whosonfirst/go-reader/v2.Reader" URI used to read raw "source" Who's On First
//     documents (because documents are indexed in a truncated form in OpenSearch). If absent, documents are read from the
//     relevant "whosonfirst-data" GitHub repository.
//   - `cache-uri={STRING}`. Optional. A valid "whosonfirst/go-cache.Cache" URI used to cache "source" documents.
func NewOpenSearchSpelunker(ctx context.Context, uri string) (spelunker.Spelunker, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	cl_uri := q.Get("client-uri")

	if cl_uri == "" {
		return nil, fmt.Errorf("Missing ?client-uri= parameter")
	}

	cl, err := client.NewClient(ctx, cl_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to create opensearch client, %w", err)
	}

	cl_u, err := url.Parse(cl_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse dsn (%s), %w", cl_uri, err)
	}

	index := cl_u.Path
	index = strings.TrimLeft(index, "/")

	if index == "" {
		return nil, fmt.Errorf("Client URI is missing path component, '%s'", cl_uri)
	}

	s := &OpenSearchSpelunker{
		client: cl,
		index:  index,
	}

	// If we don't have an explicit reader-uri we defer creating the repo until runtime
	// when we know what repo a record is part of in order to query GitHub directly.

	if q.Has("reader-uri") {

		reader_uri := q.Get("reader-uri")

		r, err := reader.NewReader(ctx, reader_uri)

		if err != nil {
			return nil, fmt.Errorf("Failed to create reader, %w", err)
		}

		s.reader = r
	}

	if q.Has("cache-uri") {

		cache_uri := q.Get("cache-uri")

		c, err := cache.NewCache(ctx, cache_uri)

		if err != nil {
			return nil, fmt.Errorf("Failed to create cache, %w", err)
		}

		s.cache = c
	}

	return s, nil
}

// facet executes 'req' and converts its aggregations into `spelunker.Faceting` instances, matching each
// aggregation name to one of 'facets'. The order of the results is not guaranteed.
func (s *OpenSearchSpelunker) facet(ctx context.Context, req *opensearchapi.SearchReq, facets []*spelunker.Facet) ([]*spelunker.Faceting, error) {

	body, err := s.searchWithIndex(ctx, req)

	if err != nil {
		return nil, fmt.Errorf("Failed to query facets, %w", err)
	}

	aggs_rsp := gjson.GetBytes(body, "aggregations")

	if !aggs_rsp.Exists() {
		return nil, fmt.Errorf("Failed to derive facets, missing")
	}

	facetings := make([]*spelunker.Faceting, 0)

	for k, rsp := range aggs_rsp.Map() {

		facet_results := make([]*spelunker.FacetCount, 0)

		buckets_rsp := rsp.Get("buckets")

		for _, b := range buckets_rsp.Array() {

			k_rsp := b.Get("key")
			v_rsp := b.Get("doc_count")

			fc := &spelunker.FacetCount{
				Key:   k_rsp.String(),
				Count: v_rsp.Int(),
			}

			facet_results = append(facet_results, fc)
		}

		var bucket_facet *spelunker.Facet

		for _, f := range facets {
			if f.String() == k {
				bucket_facet = f
				break
			}
		}

		if bucket_facet == nil {
			return nil, fmt.Errorf("Failed to determine facet for bucket key '%s'", k)
		}

		faceting := &spelunker.Faceting{
			Facet:   bucket_facet,
			Results: facet_results,
		}

		facetings = append(facetings, faceting)
	}

	return facetings, nil
}

// searchPaginated wraps all the logic for determining whether to do a cursor-based or plain-vanilla-paginated query
// for the query body 'q'.
func (s *OpenSearchSpelunker) searchPaginated(ctx context.Context, pg_opts pagination.Options, q string) (wof_spr.StandardPlacesResults, pagination.Results, error) {

	scroll_id := ""
	pre_count := false
	use_scroll := false

	if pg_opts.Method() == pagination.Cursor {
		scroll_id = pg_opts.Pointer().(string)
	}

	if scroll_id == "" {
		pre_count = true
	}

	if pre_count {

		count, err := s.countForQuery(ctx, q)

		if err != nil {
			return nil, nil, err
		}

		if count >= scroll_trigger {
			use_scroll = true
		}
	}

	var body []byte
	var err error

	if scroll_id != "" {

		// See this? Neither of these things are documented anywhere.
		// Good times...
		scroll_id = strings.TrimPrefix(scroll_id, "after-")

		req := &opensearchapi.ScrollGetReq{
			ScrollID: scroll_id,
			Params: opensearchapi.ScrollGetParams{
				ScrollID: scroll_id,
				Scroll:   scroll_duration,
			},
		}

		body, err = s.searchWithScroll(ctx, req)

	} else {

		sz := int(pg_opts.PerPage())

		from := int(pg_opts.PerPage() * (pg_opts.Pointer().(int64) - 1))

		req := &opensearchapi.SearchReq{
			Indices: []string{
				s.index,
			},
			Body: strings.NewReader(q),
			Params: opensearchapi.SearchParams{
				Size:           &sz,
				From:           &from,
				TrackTotalHits: true,
			},
		}

		if use_scroll {
			req.Params.Scroll = scroll_duration
		}

		body, err = s.searchWithIndex(ctx, req)
	}

	// To do: Check for expired scroll

	if err != nil {
		return nil, nil, fmt.Errorf("Failed to execute search, %w", err)
	}

	return s.searchResultsToSPR(ctx, pg_opts, body)
}

// searchWithIndex executes 'req', against the Spelunker index if 'req' names no indices, and returns the
// JSON-encoded response.
func (s *OpenSearchSpelunker) searchWithIndex(ctx context.Context, req *opensearchapi.SearchReq) ([]byte, error) {

	if len(req.Indices) == 0 {
		req.Indices = []string{
			s.index,
		}
	}

	// To do: Add timeout code

	rsp, err := s.client.Search(ctx, req)

	if err != nil {
		return nil, fmt.Errorf("Failed to execute search, %w", err)
	}

	// Right... so in v4 everything changed and now search returns
	// https://pkg.go.dev/github.com/opensearch-project/opensearch-go/v4/opensearchapi#SearchResp
	// https://pkg.go.dev/github.com/opensearch-project/opensearch-go/v4/opensearchapi#SearchHits
	// https://pkg.go.dev/github.com/opensearch-project/opensearch-go/v4/opensearchapi#SearchHit

	return json.Marshal(rsp)
}

// searchWithScroll fetches the next batch of a scroll described by 'req' and returns the JSON-encoded response.
func (s *OpenSearchSpelunker) searchWithScroll(ctx context.Context, req *opensearchapi.ScrollGetReq) ([]byte, error) {

	// To do: Add timeout code

	rsp, err := s.client.Scroll.Get(ctx, *req)

	if err != nil {
		return nil, fmt.Errorf("Failed to execute search, %w", err)
	}

	return json.Marshal(rsp)
}

// propsToGeoJSON wraps 'props' in a GeoJSON Feature whose Point geometry is derived from the
// "geom:latitude" and "geom:longitude" properties.
func (s *OpenSearchSpelunker) propsToGeoJSON(props []byte) []byte {

	// See this? It's a derived geometry. Still working through
	// how to signal and how to fetch full geometry...

	lat_rsp := gjson.GetBytes(props, "geom:latitude")
	lon_rsp := gjson.GetBytes(props, "geom:longitude")

	lat := lat_rsp.String()
	lon := lon_rsp.String()

	return []byte(`{"type": "Feature", "properties": ` + string(props) + `, "geometry": { "type": "Point", "coordinates": [` + lon + `,` + lat + `] } }`)
}

// countForQuery returns the total number of records matching the query body 'q'.
func (s *OpenSearchSpelunker) countForQuery(ctx context.Context, q string) (int64, error) {

	sz := 0

	req := &opensearchapi.SearchReq{
		Indices: []string{
			s.index,
		},
		Body: strings.NewReader(q),
		Params: opensearchapi.SearchParams{
			Size:           &sz,
			TrackTotalHits: true,
		},
	}

	body, err := s.searchWithIndex(ctx, req)

	if err != nil {
		return 0, fmt.Errorf("Failed to determine count for query, %w", err)
	}

	r := gjson.GetBytes(body, "hits.total.value")
	count := r.Int()

	return count, nil
}

// searchResultsToSPR converts a JSON-encoded search response into SPR results and pagination details.
// Cursor-based pagination results are returned if the response has a scroll ID.
func (s *OpenSearchSpelunker) searchResultsToSPR(ctx context.Context, pg_opts pagination.Options, body []byte) (wof_spr.StandardPlacesResults, pagination.Results, error) {

	scroll_rsp := gjson.GetBytes(body, "_scroll_id")
	scroll_id := scroll_rsp.String()

	total_rsp := gjson.GetBytes(body, "hits.total.value")
	count := total_rsp.Int()

	var pg_results pagination.Results
	var pg_err error

	// Cursor results need the per-page count from pg_opts
	if scroll_id != "" && pg_opts != nil {

		page_count := math.Ceil(float64(count) / float64(pg_opts.PerPage()))

		c_results := new(cursor.CursorResults)
		c_results.TotalCount = count
		c_results.PerPageCount = pg_opts.PerPage()
		c_results.CursorNext = scroll_id
		c_results.PageCount = int64(page_count)

		pg_results = c_results

	} else {

		if pg_opts != nil {
			pg_results, pg_err = countable.NewResultsFromCountWithOptions(pg_opts, count)
		} else {
			pg_results, pg_err = countable.NewResultsFromCount(count)
		}
	}

	if pg_err != nil {
		return nil, nil, pg_err
	}

	// START OF put me in a(nother) function

	hits_r := gjson.GetBytes(body, "hits.hits")
	count_hits := len(hits_r.Array())

	results := make([]wof_spr.StandardPlacesResult, count_hits)

	for idx, r := range hits_r.Array() {

		src := r.Get("_source")
		sp_spr, err := NewSpelunkerRecordSPR([]byte(src.String()))

		if err != nil {
			slog.Error("Failed to derive SPR from result", "index", idx, "error", err)
			return nil, nil, fmt.Errorf("Failed to derive SPR from result, %w", err)
		}

		results[idx] = sp_spr
	}

	spr_results := NewSpelunkerStandardPlacesResults(results)

	return spr_results, pg_results, nil
}

package opensearch

import (
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
)

// jsonString returns the "%v" formatting of 'v' encoded as a JSON string.
func jsonString(v any) string {
	b, _ := json.Marshal(fmt.Sprintf("%v", v))
	return string(b)
}

// Something something something do all of this with templates...

// matchAllQuery returns the query body matching all records.
func (s *OpenSearchSpelunker) matchAllQuery() string {
	return `{"query": { "match_all": {} }}`
}

// idQuery returns the query body matching the document whose ID is 'id'.
func (s *OpenSearchSpelunker) idQuery(id int64) string {
	return fmt.Sprintf(`{"query": { "ids": { "values": [ %d ] } } }`, id)
}

// Null Island

// visitingNullIslandQuery returns the query body for records at "0.0, 0.0" constrained by 'filters'.
func (s *OpenSearchSpelunker) visitingNullIslandQuery(filters []spelunker.Filter) string {

	q := s.visitingNullIslandQueryCriteria(filters)
	return fmt.Sprintf(`{"query": %s }`, q)
}

// visitingNullIslandFacetedQuery is like visitingNullIslandQuery with aggregations for 'facets'.
func (s *OpenSearchSpelunker) visitingNullIslandFacetedQuery(filters []spelunker.Filter, facets []*spelunker.Facet) string {

	q := s.visitingNullIslandQueryCriteria(filters)
	str_aggs := s.facetsToAggregations(facets)

	return fmt.Sprintf(`{"query": %s, "aggs": { %s } }`, q, str_aggs)
}

// visitingNullIslandQueryCriteria returns the "query" clause for records at "0.0, 0.0" constrained by 'filters'.
func (s *OpenSearchSpelunker) visitingNullIslandQueryCriteria(filters []spelunker.Filter) string {

	terms := []string{
		`{ "term": { "geom:latitude":  0.0  } }`,
		`{ "term": { "geom:longitude":  0.0  } }`,
	}

	str_terms := strings.Join(terms, ",")

	q := fmt.Sprintf(`{ "bool": { "must": [ %s ] } }`, str_terms)

	if len(filters) == 0 {
		return q
	}

	must := []string{
		q,
	}

	return s.mustQueryWithFiltersCriteria(must, filters)
}

// Descendants

// descendantsQuery returns the query body for descendants of 'id' constrained by 'filters'.
func (s *OpenSearchSpelunker) descendantsQuery(id int64, filters []spelunker.Filter) string {

	q := s.descendantsQueryCriteria(id, filters)
	return fmt.Sprintf(`{"query": %s }`, q)
}

// descendantsFacetedQuery is like descendantsQuery with aggregations for 'facets'.
func (s *OpenSearchSpelunker) descendantsFacetedQuery(id int64, filters []spelunker.Filter, facets []*spelunker.Facet) string {

	q := s.descendantsQueryCriteria(id, filters)
	str_aggs := s.facetsToAggregations(facets)

	return fmt.Sprintf(`{"query": %s, "aggs": { %s } }`, q, str_aggs)
}

// descendantsQueryCriteria returns the "query" clause for descendants of 'id' constrained by 'filters'.
func (s *OpenSearchSpelunker) descendantsQueryCriteria(id int64, filters []spelunker.Filter) string {

	q := fmt.Sprintf(`{ "term": { "wof:belongsto":  %d  } }`, id)

	if len(filters) == 0 {
		return q
	}

	must := []string{
		q,
	}

	return s.mustQueryWithFiltersCriteria(must, filters)
}

// hasPlacetypeQuery returns the query body for records of placetype 'pt' constrained by 'filters'.
func (s *OpenSearchSpelunker) hasPlacetypeQuery(pt string, filters []spelunker.Filter) string {

	q := s.hasPlacetypeQueryCriteria(pt, filters)
	return fmt.Sprintf(`{"query": %s }`, q)
}

// hasPlacetypeFacetedQuery is like hasPlacetypeQuery with aggregations for 'facets'.
func (s *OpenSearchSpelunker) hasPlacetypeFacetedQuery(pt string, filters []spelunker.Filter, facets []*spelunker.Facet) string {

	q := s.hasPlacetypeQueryCriteria(pt, filters)
	str_aggs := s.facetsToAggregations(facets)

	return fmt.Sprintf(`{"query": %s, "aggs": { %s } }`, q, str_aggs)
}

// hasPlacetypeQueryCriteria returns the "query" clause for records of placetype 'pt' constrained by 'filters'.
func (s *OpenSearchSpelunker) hasPlacetypeQueryCriteria(pt string, filters []spelunker.Filter) string {

	q := fmt.Sprintf(`{ "term": { "wof:placetype":  %s  } }`, jsonString(pt))

	if len(filters) == 0 {
		return q
	}

	must := []string{
		q,
	}

	return s.mustQueryWithFiltersCriteria(must, filters)
}

// hasAlternatePlacetypeQuery returns the query body for records with alternate placetype 'pt' constrained by 'filters'.
func (s *OpenSearchSpelunker) hasAlternatePlacetypeQuery(pt string, filters []spelunker.Filter) string {

	q := s.hasAlternatePlacetypeQueryCriteria(pt, filters)
	return fmt.Sprintf(`{"query": %s }`, q)
}

// hasAlternatePlacetypeFacetedQuery is like hasAlternatePlacetypeQuery with aggregations for 'facets'.
func (s *OpenSearchSpelunker) hasAlternatePlacetypeFacetedQuery(pt string, filters []spelunker.Filter, facets []*spelunker.Facet) string {

	q := s.hasAlternatePlacetypeQueryCriteria(pt, filters)
	str_aggs := s.facetsToAggregations(facets)

	return fmt.Sprintf(`{"query": %s, "aggs": { %s } }`, q, str_aggs)
}

// hasAlternatePlacetypeQueryCriteria returns the "query" clause for records with alternate placetype 'pt' constrained by 'filters'.
func (s *OpenSearchSpelunker) hasAlternatePlacetypeQueryCriteria(pt string, filters []spelunker.Filter) string {

	q := fmt.Sprintf(`{ "term": { "wof:placetype_alt":  %s  } }`, jsonString(pt))

	if len(filters) == 0 {
		return q
	}

	must := []string{
		q,
	}

	return s.mustQueryWithFiltersCriteria(must, filters)
}

// hasConcordanceQuery returns the query body for records with a matching concordance constrained by 'filters'.
func (s *OpenSearchSpelunker) hasConcordanceQuery(namespace string, predicate string, value any, filters []spelunker.Filter) string {

	q := s.hasConcordanceQueryCriteria(namespace, predicate, value, filters)
	return fmt.Sprintf(`{"query": %s }`, q)
}

// hasConcordanceFacetedQuery is like hasConcordanceQuery with aggregations for 'facets'.
func (s *OpenSearchSpelunker) hasConcordanceFacetedQuery(namespace string, predicate string, value any, filters []spelunker.Filter, facets []*spelunker.Facet) string {

	q := s.hasConcordanceQueryCriteria(namespace, predicate, value, filters)
	str_aggs := s.facetsToAggregations(facets)

	return fmt.Sprintf(`{"query": %s, "aggs": { %s } }`, q, str_aggs)
}

// wildcardPattern returns "*" for an empty string, otherwise 'v' with wildcard characters escaped.
func wildcardPattern(v string) string {

	if v == "" {
		return "*"
	}

	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `*`, `\*`)
	v = strings.ReplaceAll(v, `?`, `\?`)

	return v
}

// hasConcordanceQueryCriteria returns the "query" clause for records with a matching concordance constrained by
// 'filters'. Empty components match anything, but nothing matches if all three are empty.
func (s *OpenSearchSpelunker) hasConcordanceQueryCriteria(namespace string, predicate string, value any, filters []spelunker.Filter) string {

	var str_value string

	if value != nil {
		str_value = fmt.Sprintf("%v", value)
	}

	// Concordances are matched against "{NAMESPACE}:{PREDICATE}={VALUE}" machine tags.
	// Components which are not specified match anything.

	q := `{ "match_none": {} }`

	if namespace != "" || predicate != "" || str_value != "" {

		ns_pattern := wildcardPattern(namespace)
		pred_pattern := wildcardPattern(predicate)
		value_pattern := wildcardPattern(str_value)

		tag := fmt.Sprintf("%s:%s=%s", ns_pattern, pred_pattern, value_pattern)
		q = fmt.Sprintf(`{ "wildcard": { "wof:concordances_machinetags.keyword":  { "value": %s, "case_insensitive": true }  } }`, jsonString(tag))
	}

	slog.Debug("Concordance", "namespace", namespace, "predicate", predicate, "value", value, "query", q)

	if len(filters) == 0 {
		return q
	}

	must := []string{
		q,
	}

	return s.mustQueryWithFiltersCriteria(must, filters)
}

// getRecentQuery returns the query body for records modified within the last 'd' constrained by 'filters'.
func (s *OpenSearchSpelunker) getRecentQuery(d time.Duration, filters []spelunker.Filter) string {

	q := s.getRecentQueryCriteria(d, filters)
	return fmt.Sprintf(`{"query": %s }`, q)
}

// getRecentFacetedQuery is like getRecentQuery with aggregations for 'facets'.
func (s *OpenSearchSpelunker) getRecentFacetedQuery(d time.Duration, filters []spelunker.Filter, facets []*spelunker.Facet) string {

	q := s.getRecentQueryCriteria(d, filters)
	str_aggs := s.facetsToAggregations(facets)

	return fmt.Sprintf(`{"query": %s, "aggs": { %s } }`, q, str_aggs)
}

// getRecentQueryCriteria returns the "query" clause for records modified within the last 'd' constrained by 'filters'.
func (s *OpenSearchSpelunker) getRecentQueryCriteria(d time.Duration, filters []spelunker.Filter) string {

	now := time.Now()
	ts := now.Unix()

	then := ts - int64(d.Seconds())

	q := fmt.Sprintf(`{ "range": { "wof:lastmodified": { "gte": %d  } } }`, then)

	if len(filters) == 0 {
		return q
	}

	must := []string{
		q,
	}

	return s.mustQueryWithFiltersCriteria(must, filters)
}

// matchAllFacetedQuery returns the query body matching all records with aggregations for 'facets'.
func (s *OpenSearchSpelunker) matchAllFacetedQuery(facets []*spelunker.Facet) string {

	str_aggs := s.facetsToAggregations(facets)
	return fmt.Sprintf(`{"query": { "match_all": {} }, "aggs": { %s } }`, str_aggs)
}

// https://opensearch.org/docs/latest/aggregations/
// https://opensearch.org/docs/latest/aggregations/bucket/terms/

// searchQuery returns the query body for a search constrained by 'filters'.
func (s *OpenSearchSpelunker) searchQuery(search_opts *spelunker.SearchOptions, filters []spelunker.Filter) string {

	q := s.searchQueryCriteria(search_opts, filters)
	return fmt.Sprintf(`{"query": %s  }`, q)
}

// searchFacetedQuery is like searchQuery with aggregations for 'facets'.
func (s *OpenSearchSpelunker) searchFacetedQuery(search_opts *spelunker.SearchOptions, filters []spelunker.Filter, facets []*spelunker.Facet) string {

	q := s.searchQueryCriteria(search_opts, filters)
	str_aggs := s.facetsToAggregations(facets)

	slog.Info(str_aggs)
	return fmt.Sprintf(`{"query": %s, "aggs": { %s } }`, q, str_aggs)
}

// searchQueryCriteria returns the "query" clause matching the lower-cased search query (all terms required)
// against the "search" field, constrained by 'filters'.
func (s *OpenSearchSpelunker) searchQueryCriteria(search_opts *spelunker.SearchOptions, filters []spelunker.Filter) string {

	// This is a short-term fix to address these issues:
	// https://github.com/whosonfirst/go-whosonfirst/v5/spelunker-opensearch/issues/4
	// https://github.com/whosonfirst/go-whosonfirst/v5/spelunker-httpd/issues/20
	// In advance of addressing the actual problem:
	// https://github.com/whosonfirst/whosonfirst-opensearch/issues/2
	lower_q := strings.ToLower(search_opts.Query)

	// https://github.com/whosonfirst/go-whosonfirst/v5/spelunker-opensearch/issues/6
	// switch to https://opensearch.org/docs/latest/query-dsl/full-text/query-string/
	// https://opensearch.org/docs/latest/query-dsl/full-text/simple-query-string/

	q := fmt.Sprintf(`{ "simple_query_string": { "query": %s, "fields": ["search"], "default_operator": "AND" } }`, jsonString(lower_q))

	if len(filters) == 0 {
		return q
	}

	must := []string{
		q,
	}

	return s.mustQueryWithFiltersCriteria(must, filters)
}

// facetsToAggregations returns the comma-separated "terms" aggregations (without enclosing braces) for
// 'facets'. Unsupported facets are skipped.
func (s *OpenSearchSpelunker) facetsToAggregations(facets []*spelunker.Facet) string {

	aggs := make([]string, 0, len(facets))

	for _, f := range facets {

		var facet_field string
		name := f.String()

		switch name {
		case "isdeprecated", "is_deprecated":
			// This flag is derived in go-whosonfirst-spelunker/document and
			// assigned in go-whosonfirst-opensearch
			facet_field = "mz:is_deprecated"
		case "iscurrent", "is_current":
			facet_field = "mz:is_current"
		case "placetypealt":
			facet_field = "wof:placetype_alt"
		case "concordances_sources.keyword":
			facet_field = "wof:concordances_sources.keyword"
		case "placetype", "country", "repo", "is_ceased", "is_superseded", "is_superseding", "is_alt", "alt_label":
			facet_field = fmt.Sprintf("wof:%s", name)
		default:
			slog.Warn("Unsupported facet", "facet", name)
			continue
		}

		aggs = append(aggs, fmt.Sprintf(`%s: { "terms": { "field": %s, "size": 1000 } }`, jsonString(name), jsonString(facet_field)))
	}

	return strings.Join(aggs, ",")
}

// mustQueryWithFiltersCriteria returns a "bool" query requiring all of the clauses in 'must' and
// 'filters'. Unsupported filters are ignored.
func (s *OpenSearchSpelunker) mustQueryWithFiltersCriteria(must []string, filters []spelunker.Filter) string {

	for _, f := range filters {

		switch f.Scheme() {
		case "placetype":
			must = append(must, fmt.Sprintf(`{ "term": { "wof:placetype": %s } }`, jsonString(f.Value())))
		case "placetypealt":
			must = append(must, fmt.Sprintf(`{ "term": { "wof:placetype_alt": %s } }`, jsonString(f.Value())))
		case "country":
			must = append(must, fmt.Sprintf(`{ "term": { "wof:country": %s } }`, jsonString(f.Value())))
		case "iscurrent":
			must = append(must, fmt.Sprintf(`{ "term": { "mz:is_current": %s } }`, jsonString(f.Value())))
		case "isdeprecated":
			must = append(must, fmt.Sprintf(`{ "term": { "mz:is_deprecated": %s } }`, jsonString(f.Value())))
		default:
			slog.Warn("Unsupported filter scheme", "scheme", f.Scheme())
		}
	}

	str_must := strings.Join(must, ",")

	return fmt.Sprintf(`{ "bool": { "must": [ %s ] } }`, str_must)
}

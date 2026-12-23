package spelunker

import (
	"fmt"
	"sort"
	"strings"
)

// ParseConcordanceTriple parses a Flickr-style concordance string ("ns", "ns:pred", or "ns:pred=value")
// into its namespace, predicate, and value components. Wildcard "*" components are returned as "".
func ParseConcordanceTriple(raw string) (string, string, string) {
	left, value, _ := strings.Cut(raw, "=")
	ns, pred, _ := strings.Cut(left, ":")

	if ns == "*" {
		ns = ""
	}

	if pred == "*" {
		pred = ""
	}

	if value == "*" {
		value = ""
	}

	return ns, pred, value
}

// GroupConcordanceSources sums the counts of "namespace:predicate" concordance sources by namespace,
// returning them ordered by count, largest first.
func GroupConcordanceSources(counts []*FacetCount) []*FacetCount {

	grouped_counts := make([]*FacetCount, 0)
	lookup := make(map[string]*FacetCount)

	for _, source_count := range counts {

		parts := strings.Split(source_count.Key, ":")
		ns := parts[0]

		ns_count, exists := lookup[ns]

		if !exists {

			ns_count = &FacetCount{
				Key: ns,
			}

			lookup[ns] = ns_count
			grouped_counts = append(grouped_counts, ns_count)
		}

		ns_count.Count += source_count.Count
	}

	sort.SliceStable(grouped_counts, func(i, j int) bool {
		return grouped_counts[i].Count > grouped_counts[j].Count
	})

	return grouped_counts
}

// Concordance implements the `MachineTag` interface for records from external sources that Who's On First records have concordances with.
type Concordance struct {
	MachineTag
	namespace string
	predicate string
	value     any
}

// NewConcordanceFromString derives a new `Concordance` instance from 'str_concordance' which is expected to take the form of:
//
//	{NAMESPACE}:{PREDICATE}={VALUE}
func NewConcordanceFromString(str_concordance string) (*Concordance, error) {
	return nil, ErrNotImplemented
}

// NewConcordanceFromString derives a new `Concordance` instance from 'namespace' and 'predicate' and 'value'.
func NewConcordanceFromTriple(namespace string, predicate string, value any) *Concordance {

	c := &Concordance{
		namespace: namespace,
		predicate: predicate,
		value:     value,
	}

	return c
}

// Namespace returns the namespace associated with 'c'.
func (c *Concordance) Namespace() string {
	return c.namespace
}

// Predicate returns the predicate associated with 'c'.
func (c *Concordance) Predicate() string {
	return c.predicate
}

// Concordance returns the value associated with 'c'.
func (c *Concordance) Value() any {
	return c.value
}

// String returns the string representation of 'c'.
func (c *Concordance) String() string {

	var str_concordance string

	switch {
	case c.namespace != "" && c.predicate != "" && c.value != "":
		str_concordance = fmt.Sprintf("%s:%s=%v", c.namespace, c.predicate, c.value)
	case c.namespace != "" && c.predicate != "":
		str_concordance = fmt.Sprintf("%s:%s=", c.namespace, c.predicate)
	case c.namespace != "" && c.value != "":
		str_concordance = fmt.Sprintf("%s:=%v", c.namespace, c.value)
	case c.predicate != "" && c.value != "":
		str_concordance = fmt.Sprintf(":%s=%v", c.predicate, c.value)
	case c.namespace != "":
		str_concordance = fmt.Sprintf("%s:", c.namespace)
	case c.predicate != "":
		str_concordance = fmt.Sprintf(":%s=", c.predicate)
	case c.value != "":
		str_concordance = fmt.Sprintf(":=%v", c.value)
	}

	return str_concordance
}

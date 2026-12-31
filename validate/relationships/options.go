package relationships

import (
	"fmt"
	"strconv"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
)

// ConcordancePolicy determines when a mapped placetype can satisfy ancestry.
type ConcordancePolicy int

const (
	ConcordancesDisabled ConcordancePolicy = iota
	ConcordancesWithCorePlacetype
	ConcordancesAlways
)

// LineageRule groups non-deprecated phases by an identity property. By default
// string identifiers retain leading zeros. PositiveInteger normalizes numeric IDs.
type LineageRule struct {
	// IdentityProperty names the property shared by phases of the same entity.
	IdentityProperty string
	// PositiveInteger accepts only positive decimal IDs and removes leading zeros.
	PositiveInteger bool
	// SingleHead reports multiple records with no declared predecessors.
	SingleHead bool
	// SingleTail reports multiple records with no declared successors.
	SingleTail bool
	// RequireConnected checks that links in either direction connect the group.
	RequireConnected bool
}

// Options controls interpretation, not permission to write. The zero value
// checks core wof:placetype ancestry without imposing a linear history.
type Options struct {
	// PlacetypeProperty names the property to read instead of wof:placetype.
	PlacetypeProperty string
	// Specification defines allowed ancestry. Nil selects the core WOF specification.
	Specification *placetypes.WOFPlacetypeSpecification
	// ConcordanceNamespace selects the mapping used to resolve equivalent types.
	ConcordanceNamespace string
	// ConcordancePolicy controls when mapped types may satisfy ancestry checks.
	ConcordancePolicy ConcordancePolicy
	// Lineages selects optional history checks by placetype name.
	Lineages map[string]LineageRule
	// InactiveParentIsError promotes a current child's inactive-parent warning to an error.
	InactiveParentIsError bool
	// UpdateBelongsTo includes newly inherited nonnegative IDs in membership edits.
	UpdateBelongsTo bool
}

func (opts *Options) prepare() error {

	if opts.PlacetypeProperty == "" {
		opts.PlacetypeProperty = "wof:placetype"
	}

	if opts.Specification == nil {
		spec, err := placetypes.DefaultWOFPlacetypeSpecification()

		if err != nil {
			return fmt.Errorf("Failed to load placetypes, %w", err)
		}

		opts.Specification = spec
	}

	switch opts.ConcordancePolicy {
	case ConcordancesDisabled:
	case ConcordancesWithCorePlacetype, ConcordancesAlways:
		if opts.ConcordanceNamespace == "" {
			return fmt.Errorf("Missing placetype concordance namespace")
		}
	default:
		return fmt.Errorf("Invalid concordance policy %d", opts.ConcordancePolicy)
	}

	for name, rule := range opts.Lineages {
		if name == "" || rule.IdentityProperty == "" {
			return fmt.Errorf("Lineage rules require a placetype and an identity property")
		}
	}

	return nil
}

func (opts Options) validParent(child, parent *placetypes.WOFPlacetype) bool {

	resolve := opts.ConcordancePolicy == ConcordancesAlways

	if opts.ConcordancePolicy == ConcordancesWithCorePlacetype {
		resolve = child.IsCorePlacetype() || parent.IsCorePlacetype()
	}

	if resolve {
		return opts.Specification.IsAncestorWithConcordances(child, parent, opts.ConcordanceNamespace)
	}

	return opts.Specification.IsAncestor(child, parent)
}

func (opts Options) logicalKey(name string, body []byte) string {

	rule, ok := opts.Lineages[name]

	if !ok {
		return ""
	}

	value := gjson.GetBytes(body, "properties."+rule.IdentityProperty)

	if value.Type != gjson.String && value.Type != gjson.Number {
		return ""
	}

	id := value.String()

	if id == "" {
		return ""
	}

	if rule.PositiveInteger {
		number, err := strconv.ParseInt(id, 10, 64)

		if err != nil || number <= 0 {
			return ""
		}

		id = strconv.FormatInt(number, 10)
	}

	return name + ":" + id
}

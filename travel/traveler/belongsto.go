package traveler

import (
	"context"
	"fmt"
	"slices"

	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// BelongsToTravelFunc defines a custom callback function to be invoked for records matching a "wof:belongsto"
// condition. It receives the body of the record and the matching ID that it belongs to.
type BelongsToTravelFunc func(context.Context, []byte, int64) error

// BelongsToTravelRecordFunc is like BelongsToTravelFunc but also receives the record's path from the iterator.
type BelongsToTravelRecordFunc func(context.Context, string, []byte, int64) error

// BelongsToTraveler iterates over records and invokes Callback (or PathCallback) for those matching its criteria.
type BelongsToTraveler struct {
	// Callback is a `BelongsToTravelFunc` function to be invoked for records matching a "wof:belongsto" condition.
	Callback BelongsToTravelFunc
	// PathCallback, if non-nil, is invoked instead of Callback and also receives the record's iterator path.
	PathCallback BelongsToTravelRecordFunc
	// IteratorURI is a valid `whosonfirst/go-whosonfirst/v5/iterate` URI used to crawl (iterate) records.
	IteratorURI string
	// BelongsTo is the list of WOF IDs that matching records should belong to.
	BelongsTo []int64
	// Once, if true, invokes the callback at most once per record even when multiple IDs in BelongsTo match.
	Once bool
	// MatchParentID, if true, also matches each record's "wof:parent_id" property against BelongsTo.
	MatchParentID bool
	// MatchHierarchy, if true, also matches IDs in each record's "wof:hierarchy" property against BelongsTo.
	MatchHierarchy bool
}

// NewDefaultBelongsToTravelFunc returns a `BelongsToTravelFunc` instance that prints metadata about records
// matching a "wof:belongsto" condition to STDOUT.
func NewDefaultBelongsToTravelFunc() (BelongsToTravelFunc, error) {

	cb := func(ctx context.Context, f []byte, container_id int64) error {

		id, err := properties.Id(f)

		if err != nil {
			return fmt.Errorf("Failed to derive ID, %w", err)
		}

		name, err := properties.Name(f)

		if err != nil {
			return fmt.Errorf("Failed to derive name, %w", err)
		}

		fmt.Printf("%s (%d) belongs to %d\n", name, id, container_id)
		return nil
	}

	return cb, nil
}

// NewDefaultBelongsToTraveler returns a `BelongsToTraveler` with default values. Specifically
// one that expects to iterate documents in `repo://` mode, using a default callback function (defined
// by `NewDefaultBelongsToTravelFunc`) and an empty list of the IDs that matching records should belong
// to.
func NewDefaultBelongsToTraveler() (*BelongsToTraveler, error) {

	cb, err := NewDefaultBelongsToTravelFunc()

	if err != nil {
		return nil, fmt.Errorf("Failed to create DefaultBelongsToTravelFunc, %v", err)
	}

	belongs := make([]int64, 0)

	t := BelongsToTraveler{
		Callback:    cb,
		IteratorURI: "repo://",
		BelongsTo:   belongs,
	}

	return &t, nil
}

// Travel iterates through all the records emitted by 'uris', skipping alternate geometry files, and invokes
// `t.Callback` (or `t.PathCallback`, if set) for each matching ID defined in `t.BelongsTo`.
func (t *BelongsToTraveler) Travel(ctx context.Context, uris ...string) error {

	iter, err := iterate.NewIterator(ctx, t.IteratorURI)

	if err != nil {
		return fmt.Errorf("Failed to create new iterator, %w", err)
	}

	defer iter.Close()

	for rec, err := range iter.Iterate(ctx, uris...) {

		if err != nil {
			return fmt.Errorf("Failed to iterate URIs, %w", err)
		}

		is_alt, alt_err := uri.IsAltFile(rec.Path)

		if alt_err == nil && is_alt {
			rec.Body.Close()
			continue
		}

		f, err := rec.ReadAllAndClose()

		if err != nil {
			return fmt.Errorf("Unable to load '%s' because %w", rec.Path, err)
		}

		if alt_err != nil {

			label, label_err := properties.AltLabel(f)

			if label_err != nil {
				return fmt.Errorf("Unable to determine alt label for '%s' because %w", rec.Path, label_err)
			}

			if label != "" {
				continue
			}
		}

		candidates := properties.BelongsTo(f)

		if t.MatchParentID {

			parent_id, parent_err := properties.ParentId(f)

			if parent_err == nil && parent_id >= 0 {

				if !slices.Contains(candidates, parent_id) {
					candidates = append(candidates, parent_id)
				}
			}
		}

		if t.MatchHierarchy {

			hierarchies := properties.Hierarchies(f)

			for _, hier := range hierarchies {

				for _, id := range hier {

					if !slices.Contains(candidates, id) {
						candidates = append(candidates, id)
					}
				}
			}
		}

		matched := false

		for _, id := range candidates {

			for _, test := range t.BelongsTo {

				if test != id {
					continue
				}

				if t.PathCallback != nil {
					err = t.PathCallback(ctx, rec.Path, f, id)
				} else {
					err = t.Callback(ctx, f, id)
				}

				if err != nil {
					return fmt.Errorf("Unable to process '%s' because %w", rec.Path, err)
				}

				matched = true

				if t.Once {
					break
				}
			}

			if matched && t.Once {
				break
			}
		}
	}

	return nil
}

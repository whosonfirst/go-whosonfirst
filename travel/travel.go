package travel

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
)

// TravelFunc is a callback function to be invoked for each GeoJSON Feature encountered during a travel session. It
// receives the body of the Feature and its step number.
type TravelFunc func(context.Context, []byte, int64) error

// TravelOptions is a struct containing configuration details for a travel session.
type TravelOptions struct {
	// Callback is the function to be invoked for each GeoJSON Feature encountered during a travel session. It may be
	// invoked concurrently.
	Callback TravelFunc
	// Reader is the `reader.Reader` instance used to load GeoJSON Feature data.
	Reader reader.Reader
	// Timings is a boolean flag to indicate whether to log timing information.
	Timings bool
	// Singleton is a boolean flag which, if true, means that a record already traveled will not be traveled again.
	Singleton bool
	// Supersedes is a boolean flag to indicate whether a travel session should include the records that a feature supersedes.
	Supersedes bool
	// SupersededBy is a boolean flag to indicate whether a travel session should include the records that a feature is superseded by.
	SupersededBy bool
	// ParentID is a boolean flag to indicate whether a travel session should include a feature's parent record.
	ParentID bool
	// Hierarchy is a boolean flag to indicate whether a travel session should include the records in a feature's hierarchies.
	Hierarchy bool
}

// DefaultTravelFunc returns a TravelFunc callback function that prints the current step, the feature's ID and name as well as its inception and cessation dates.
func DefaultTravelFunc() (TravelFunc, error) {

	f := func(ctx context.Context, body []byte, step int64) error {

		id, err := properties.Id(body)

		if err != nil {
			return fmt.Errorf("Failed to derive ID, %w", err)
		}

		label, err := properties.Name(body)

		if err != nil {
			return fmt.Errorf("Failed to derive name, %w", err)
		}

		inception := properties.Inception(body)
		cessation := properties.Cessation(body)

		is_deprecated := ""

		deprecated, err := properties.IsDeprecated(body)

		if err != nil {
			return err
		}

		if deprecated.IsKnown() && deprecated.IsTrue() {
			is_deprecated = "DEPRECATED"
		}

		fmt.Printf("[%d] %d %s [%s] [%s] %s\n", step, id, label, inception, cessation, is_deprecated)
		return nil
	}

	return f, nil
}

// DefaultTravelOptions returns a TravelOptions struct configured as a singleton, using the DefaultTravelFunc callback
// and a `null://` reader, with no relationships enabled.
func DefaultTravelOptions() (*TravelOptions, error) {

	cb, err := DefaultTravelFunc()

	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	r, err := reader.NewReader(ctx, "null://")

	if err != nil {
		return nil, err
	}

	opts := TravelOptions{
		Callback:     cb,
		Reader:       r,
		Singleton:    true,
		Supersedes:   false,
		SupersededBy: false,
		ParentID:     false,
		Hierarchy:    false,
	}

	return &opts, nil
}

// Traveler is a struct for walking the records related to a Who's On First record: its parent, the records in its
// hierarchies and those it supersedes or is superseded by.
type Traveler struct {
	// Options is a TravelOptions struct containing configuration details for the travel session.
	Options *TravelOptions
	// mu guards travelog and Step.
	mu *sync.Mutex
	// travelog maps record IDs to the number of times they have been visited.
	travelog map[int64]int
	// Step is the number of the most recent step, that is the number of records passed to the callback.
	Step int64
}

// NewTraveler constructs a [Traveler] with the supplied options.
func NewTraveler(opts *TravelOptions) (*Traveler, error) {

	travelog := make(map[int64]int)

	mu := new(sync.Mutex)

	t := Traveler{
		Options:  opts,
		mu:       mu,
		travelog: travelog,
		Step:     0,
	}

	return &t, nil
}

// GetStep returns the number of the most recent step in a concurrency-safe manner.
func (t *Traveler) GetStep() int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.Step
}

// TravelFeature invokes the callback for the GeoJSON feature f and then follows its configured relationships
// concurrently. Errors encountered while traveling related records are joined and returned. It returns ctx.Err() if ctx is done.
func (t *Traveler) TravelFeature(ctx context.Context, f []byte) error {

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		// pass
	}

	opts := t.Options

	id, err := properties.Id(f)

	if err != nil {
		return fmt.Errorf("Failed to derive ID for %d, %w", id, err)
	}

	// Checking and recording the visit happens under one lock so that only one Go routine can claim a record
	t.mu.Lock()

	if opts.Singleton && t.travelog[id] > 0 {
		t.mu.Unlock()
		return nil
	}

	t.travelog[id] += 1

	t.Step += 1
	step := t.Step

	t.mu.Unlock()

	t1 := time.Now()

	if opts.Timings {

		defer func() {
			log.Printf("time to travel feature ID %d %v\n", id, time.Since(t1))
		}()
	}

	cb := opts.Callback
	err = cb(ctx, f, step)

	if err != nil {

		// A failed callback does not count as a visit
		t.mu.Lock()
		t.travelog[id] -= 1

		if t.travelog[id] == 0 {
			delete(t.travelog, id)
		}

		t.mu.Unlock()

		return err
	}

	wg := new(sync.WaitGroup)
	errs_mu := new(sync.Mutex)
	errs := make([]error, 0)

	append_err := func(e error) {

		if e == nil {
			return
		}

		errs_mu.Lock()
		errs = append(errs, e)
		errs_mu.Unlock()
	}

	if opts.ParentID {

		wg.Go(func() {
			p_err := t.travelParent(ctx, f)
			append_err(p_err)
		})
	}

	if opts.Supersedes {

		wg.Go(func() {
			s_err := t.travelSupersedes(ctx, f)
			append_err(s_err)
		})
	}

	if opts.SupersededBy {

		wg.Go(func() {
			sb_err := t.travelSupersededBy(ctx, f)
			append_err(sb_err)
		})
	}

	if opts.Hierarchy {

		wg.Go(func() {
			h_err := t.travelHierarchies(ctx, f, id)
			append_err(h_err)
		})
	}

	wg.Wait()

	return errors.Join(errs...)
}

// TravelID loads the record for id and passes it to TravelFeature.
// The ID must be able to be read by the Traveler's `reader.Reader` instance defined in the `TravelOptions`.
func (t *Traveler) TravelID(ctx context.Context, id int64) error {

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		// pass
	}

	opts := t.Options

	f, err := wof_reader.LoadBytes(ctx, opts.Reader, id)

	if err != nil {
		return err
	}

	return t.TravelFeature(ctx, f)
}

// travelParent will travel the record for the value of the "wof:parent_id" property in 'f'.
// Special-case parent IDs (< 0) are skipped.
func (t *Traveler) travelParent(ctx context.Context, f []byte) error {

	parent_id, err := properties.ParentId(f)

	if err != nil {
		return fmt.Errorf("Failed to derive parent ID, %w", err)
	}

	if parent_id < 0 {
		return nil
	}

	return t.TravelID(ctx, parent_id)
}

// travelSupersedes will travel the records for the values of the "wof:supersedes" property in 'f'.
func (t *Traveler) travelSupersedes(ctx context.Context, f []byte) error {

	supersedes := properties.Supersedes(f)
	errs := make([]error, 0)

	for _, id := range supersedes {

		err := t.TravelID(ctx, id)

		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// travelSupersededBy will travel the records for the values of the "wof:superseded_by" property in 'f'.
func (t *Traveler) travelSupersededBy(ctx context.Context, f []byte) error {

	superseded_by := properties.SupersededBy(f)
	errs := make([]error, 0)

	for _, id := range superseded_by {

		err := t.TravelID(ctx, id)

		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// travelHierarchies will travel the records for the values of the "wof:hierarchy" property in 'f', skipping 'self_id'.
func (t *Traveler) travelHierarchies(ctx context.Context, f []byte, self_id int64) error {

	hierarchies := properties.Hierarchies(f)
	errs := make([]error, 0)

	for _, hier := range hierarchies {

		for _, id := range hier {

			if id == self_id {
				continue
			}

			err := t.TravelID(ctx, id)

			if err != nil {
				errs = append(errs, err)
			}
		}
	}

	return errors.Join(errs...)
}

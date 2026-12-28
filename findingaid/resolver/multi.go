package resolver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
)

// MultiResolver implements the `Resolver` interface for resolving data using one or more `Resolver` instances.
type MultiResolver struct {
	// Resolver is the embedded interface; it is left nil and its methods are implemented by MultiResolver.
	Resolver
	// resolvers are the child resolvers, tried in order.
	resolvers []Resolver
}

func init() {
	ctx := context.Background()
	RegisterResolver(ctx, "multi", NewMultiResolver)
}

// NewMultiResolver will return a new `Resolver` instance for resolving data using one or more `Resolver` instances.
// 'uri' takes the form of multi://?resolver={RESOLVER_URI}, with one ?resolver= parameter per child resolver.
func NewMultiResolver(ctx context.Context, uri string) (Resolver, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URL, %w", err)
	}

	q := u.Query()

	if !q.Has("resolver") {
		return nil, fmt.Errorf("URI has no ?resolver= parameters")
	}

	resolvers := make([]Resolver, len(q["resolver"]))

	for idx, r_uri := range q["resolver"] {

		r, err := NewResolver(ctx, r_uri)

		if err != nil {
			return nil, fmt.Errorf("Failed to create resolver for '%s', %w", r_uri, err)
		}

		resolvers[idx] = r
	}

	multi_r := &MultiResolver{
		resolvers: resolvers,
	}

	return multi_r, nil
}

// GetRepo returns the name of the repository associated with this ID from the first child `Resolver` that succeeds.
// Errors from child resolvers are logged at the debug level and skipped. If all of them report ErrNotFound then
// ErrNotFound is returned; otherwise the last error of any other kind is returned.
func (r *MultiResolver) GetRepo(ctx context.Context, id int64) (string, error) {

	var last_err error

	for _, other_r := range r.resolvers {

		repo, err := other_r.GetRepo(ctx, id)

		if err != nil {

			slog.Debug("Failed to get repo", "id", id, "resolver", fmt.Sprintf("%T", other_r), "error", err)

			if !errors.Is(err, ErrNotFound) {
				last_err = err
			}

			continue
		}

		return repo, nil
	}

	if last_err != nil {
		return "", fmt.Errorf("Failed to get repo, %w", last_err)
	}

	return "", ErrNotFound
}

// Close closes each child resolver in turn, returning the first error encountered.
func (r *MultiResolver) Close() error {

	for _, other_r := range r.resolvers {

		err := other_r.Close()

		if err != nil {
			return err
		}
	}

	return nil
}

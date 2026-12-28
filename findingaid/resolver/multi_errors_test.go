package resolver

import (
	"context"
	"errors"
	"testing"
)

// failingResolver is a Resolver whose GetRepo method always returns 'err'.
type failingResolver struct {
	Resolver
	// err is the error returned by GetRepo.
	err error
}

// GetRepo returns r.err.
func (r *failingResolver) GetRepo(ctx context.Context, id int64) (string, error) {
	return "", r.err
}

func TestMultiResolverErrors(t *testing.T) {

	ctx := context.Background()

	not_found := &failingResolver{err: ErrNotFound}

	multi_r := &MultiResolver{
		resolvers: []Resolver{not_found, not_found},
	}

	_, err := multi_r.GetRepo(ctx, 1)

	if err != ErrNotFound {
		t.Fatalf("Expected ErrNotFound but got %v", err)
	}

	broken_err := errors.New("Connection refused")
	broken := &failingResolver{err: broken_err}

	multi_r = &MultiResolver{
		resolvers: []Resolver{broken, not_found},
	}

	_, err = multi_r.GetRepo(ctx, 1)

	if !errors.Is(err, broken_err) || errors.Is(err, ErrNotFound) {
		t.Fatalf("Expected the resolver error but got %v", err)
	}
}

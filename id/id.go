package id

import (
	"context"
	"fmt"
	"sync"

	_ "github.com/aaronland/go-brooklynintegers-api/v2"

	"github.com/sfomuseum/id"
)

// ID_PROVIDER is the context key used to supply a custom id.Provider[int64].
const ID_PROVIDER string = "org.whosonfirst.id.provider"

// default_provider creates, on first use, the shared "brooklynintegers://" provider.
var default_provider = sync.OnceValues(func() (id.Provider[int64], error) {
	return id.NewInt64Provider(context.Background(), "brooklynintegers://")
})

// NewId returns a new unique identifier from the `Provider` returned by NewProvider for 'ctx'.
// It returns an error if no provider is available or the provider fails.
func NewId(ctx context.Context) (int64, error) {

	pr, err := NewProvider(ctx)

	if err != nil {
		return 0, err
	}

	return pr.NewId(ctx)
}

// ContextWithProvider returns a copy of ctx that carries pr, to be picked up by NewProvider.
func ContextWithProvider(ctx context.Context, pr id.Provider[int64]) context.Context {
	return context.WithValue(ctx, ID_PROVIDER, pr)
}

// ContextWithProxyProvider wraps pr in a proxy provider backed by an in-memory pool of pre-fetched IDs
// and returns a copy of ctx that carries it. If pr is nil the default provider is used as the source.
// The pool is filled before returning. Callers should Close the provider (retrievable with NewProvider) when done.
func ContextWithProxyProvider(ctx context.Context, pr id.Provider[int64]) (context.Context, error) {

	if pr == nil {

		default_pr, err := default_provider()

		if err != nil {
			return nil, fmt.Errorf("Failed to create default provider, %w", err)
		}

		pr = default_pr
	}

	pool, err := id.NewMemoryPool[int64](ctx, "memory://")

	if err != nil {
		return nil, fmt.Errorf("Failed to create memory pool, %w", err)
	}

	proxy_pr, err := id.NewPooledProviderWithOptions(ctx, &id.PooledProviderOptions[int64]{
		Provider:    pr,
		Pool:        pool,
		PoolSize:    id.DefaultPoolSize,
		MinPoolSize: id.DefaultPoolSize / 2,
	})

	if err != nil {
		return nil, fmt.Errorf("Failed to create proxy provider, %w", err)
	}

	return ContextWithProvider(ctx, proxy_pr), nil
}

// NewProvider returns the id.Provider stored in ctx under ID_PROVIDER, if any.
// Otherwise it returns a shared default "brooklynintegers://" provider.
func NewProvider(ctx context.Context) (id.Provider[int64], error) {

	if v := ctx.Value(ID_PROVIDER); v != nil {

		pr, ok := v.(id.Provider[int64])

		if !ok {
			return nil, fmt.Errorf("Invalid ID provider %T", v)
		}

		return pr, nil
	}

	return default_provider()
}

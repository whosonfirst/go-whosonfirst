package cache

import (
	"context"

	"github.com/aaronland/go-roster/v2"
)

// CacheManager defines an interface for storing and retrieving features (as FeatureCache records).
type CacheManager interface {
	// CacheFeature stores the JSON-encoded feature and returns the resulting FeatureCache.
	CacheFeature(context.Context, []byte) (*FeatureCache, error)
	// GetFeatureCache returns the FeatureCache for the feature ID (see FeatureIdFromBytes).
	GetFeatureCache(context.Context, string) (*FeatureCache, error)
	// Close releases any resources held by the manager.
	Close() error
}

// registry maps URI schemes to CacheManager initialization functions.
var registry = roster.NewRegistry[CacheManager]()

// CacheManagerInitializationFunc is a function used to create a CacheManager from a URI.
type CacheManagerInitializationFunc = roster.Factory[CacheManager]

// MustRegisterCacheManager is like RegisterCacheManager but panics if registration fails.
func MustRegisterCacheManager(ctx context.Context, scheme string, fn CacheManagerInitializationFunc) {

	err := RegisterCacheManager(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterCacheManager registers 'fn' as the function used to create CacheManager instances for 'scheme'.
func RegisterCacheManager(ctx context.Context, scheme string, fn CacheManagerInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewCacheManager returns a new CacheManager for 'uri', using the initialization function registered for its scheme.
func NewCacheManager(ctx context.Context, uri string) (CacheManager, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered cache_manager schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}

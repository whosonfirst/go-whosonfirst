package id

import (
	"context"
	"testing"

	"github.com/sfomuseum/id"
)

type testProvider struct {
	next int64
}

func (p *testProvider) NewId(ctx context.Context) (int64, error) {
	return p.next, nil
}

func (p *testProvider) Close() error {
	return nil
}

func TestNewProviderFromContext(t *testing.T) {

	ctx := ContextWithProvider(context.Background(), &testProvider{next: 12345})

	pr, err := NewProvider(ctx)

	if err != nil {
		t.Fatalf("Failed to create provider, %v", err)
	}

	v, err := pr.NewId(ctx)

	if err != nil {
		t.Fatalf("Failed to create ID, %v", err)
	}

	if v != 12345 {
		t.Fatalf("Unexpected ID, %d", v)
	}

	v, err = NewId(ctx)

	if err != nil {
		t.Fatalf("Failed to create ID, %v", err)
	}

	if v != 12345 {
		t.Fatalf("Unexpected ID from NewId, %d", v)
	}
}

func TestContextWithProxyProvider(t *testing.T) {

	ctx, err := ContextWithProxyProvider(context.Background(), &testProvider{next: 42})

	if err != nil {
		t.Fatalf("Failed to create proxy provider context, %v", err)
	}

	pr, err := NewProvider(ctx)

	if err != nil {
		t.Fatalf("Failed to create provider, %v", err)
	}

	defer pr.Close()

	px, ok := pr.(*id.ProxyProvider[int64])

	if !ok {
		t.Fatalf("Expected proxy provider, got %T", pr)
	}

	n, err := px.Len(ctx)

	if err != nil {
		t.Fatalf("Failed to get pool length, %v", err)
	}

	if n != id.DefaultPoolSize {
		t.Fatalf("Expected pool of %d, got %d", id.DefaultPoolSize, n)
	}

	v, err := NewId(ctx)

	if err != nil {
		t.Fatalf("Failed to create ID, %v", err)
	}

	if v != 42 {
		t.Fatalf("Unexpected ID, %d", v)
	}
}

func TestNewProviderInvalidContextValue(t *testing.T) {

	ctx := context.WithValue(context.Background(), ID_PROVIDER, "not a provider")

	_, err := NewProvider(ctx)

	if err == nil {
		t.Fatal("Expected error for invalid provider")
	}
}

func TestNewProviderDefault(t *testing.T) {

	ctx := context.Background()

	var p1, p2 id.Provider[int64]

	p1, err := NewProvider(ctx)

	if err != nil {
		t.Fatalf("Failed to create default provider, %v", err)
	}

	p2, err = NewProvider(ctx)

	if err != nil {
		t.Fatalf("Failed to create default provider, %v", err)
	}

	if p1 != p2 {
		t.Fatal("Expected default provider to be shared")
	}
}

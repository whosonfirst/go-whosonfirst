package graph

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// Load reads principal records from WOF iterator sources. An optional visit
// function can extract application-specific metadata while the body is available.
func Load(ctx context.Context, iterator_uri string, sources []string, visit func(*Record, []byte) error) (g *Graph, err error) {

	iter, err := iterate.NewIterator(ctx, iterator_uri)
	if err != nil {
		return nil, fmt.Errorf("Failed to create iterator, %w", err)
	}
	defer func() {
		err = errors.Join(err, iter.Close())
	}()

	g = New()
	for _, source := range sources {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		for rec, iter_err := range iter.Iterate(ctx, source) {
			if iter_err != nil {
				return nil, fmt.Errorf("Failed to iterate %s, %w", source, iter_err)
			}

			skip := strings.HasSuffix(rec.Path, "~")
			if !skip && strings.Contains(rec.Path, "-alt-") {
				skip, err = uri.IsAlternateGeometry(rec.Path)
			}
			if skip || err != nil {
				err = errors.Join(err, rec.Body.Close())
				if err != nil {
					return nil, err
				}
				continue
			}

			body, err := rec.ReadAllAndClose()

			if err != nil {
				return nil, fmt.Errorf("Failed to read %s, %w", rec.Path, err)
			}
			if alt.IsAlt(body) {
				continue
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			r, err := g.Add(source, rec.Path, body)
			if err != nil {
				return nil, err
			}
			if visit != nil {
				err = visit(r, body)
				if err != nil {
					return nil, fmt.Errorf("Failed to process %s, %w", rec.Path, err)
				}
			}
		}
	}
	return g, ctx.Err()
}

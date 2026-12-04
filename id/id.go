package id

import (
	"context"

	_ "github.com/aaronland/go-brooklynintegers-api/v2"
	
	"github.com/sfomuseum/id"
)

func NewID() (int64, error) {

	ctx := context.Background()
	
	pr, err := id.NewInt64Provider(ctx, "brooklynintegers://")

	if err != nil {
		return 0, err
	}

	return pr.NewId(ctx)
}

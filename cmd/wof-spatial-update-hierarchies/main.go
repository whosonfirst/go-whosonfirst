package main

import (
	"context"
	"log"

	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/pmtiles"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/sqlite"

	"github.com/whosonfirst/go-whosonfirst/v5/app/spatial/hierarchy/update"
)

func main() {

	ctx := context.Background()
	err := update.Run(ctx)

	if err != nil {
		log.Fatal(err)
	}
}

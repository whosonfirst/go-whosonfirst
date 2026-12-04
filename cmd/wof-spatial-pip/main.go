package main

import (
	"context"
	"log"

	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/pmtiles"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/sqlite"

	"github.com/whosonfirst/go-whosonfirst/v5/app/spatial/pip"
)

func main() {

	ctx := context.Background()
	err := pip.Run(ctx)

	if err != nil {
		log.Fatal(err)
	}
}

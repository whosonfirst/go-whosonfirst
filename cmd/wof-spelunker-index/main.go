package main

import (
	"context"
	"log"

	"github.com/whosonfirst/go-whosonfirst/v5/app/spelunker/index"	
)

func main() {

	ctx := context.Background()
	err := index.Run(ctx)

	if err != nil {
		log.Fatalf("Failed to index spelunker, %v", err)
	}
}

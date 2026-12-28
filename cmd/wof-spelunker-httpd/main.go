package main

import (
	"context"
	"log"

	"github.com/whosonfirst/go-whosonfirst/v5/app/spelunker/httpd/server"
)

func main() {

	ctx := context.Background()
	err := server.Run(ctx)

	if err != nil {
		log.Fatalf("Failed to run spelunker server, %v", err)
	}
}

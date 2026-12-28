package main

// This tool does NOT load any `database/sql` drivers. It is provided as an example of code that might do so (load `database/sql` drivers) and use the `app/database/sql/tables/prune` package to prune database tables.

import (
	"context"
	"log"

	"github.com/whosonfirst/go-whosonfirst/v5/app/database/sql/tables/prune"
)

func main() {

	ctx := context.Background()
	err := prune.Run(ctx)

	if err != nil {
		log.Fatalf("Failed to prune, %v", err)
	}
}

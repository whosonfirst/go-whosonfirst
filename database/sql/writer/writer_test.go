package writer

import (
	"context"
	"testing"

	_ "modernc.org/sqlite"
)

func TestNewSQLWriterIndexAlt(t *testing.T) {

	ctx := context.Background()

	wr, err := NewSQLWriter(ctx, "wof-sql://sqlite?dsn=:memory:&spr=true&index-alt=spr")

	if err != nil {
		t.Fatalf("Failed to create writer with index-alt parameter, %v", err)
	}

	wr.Close(ctx)
}

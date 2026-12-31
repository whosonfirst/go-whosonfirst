package experimental

import (
	"strings"
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

func TestExperimentalCommand(t *testing.T) {

	ctx := t.Context()
	cmd, err := wof.NewCommand(ctx, "experimental://")

	if err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{{"-h"}, {"graph", "--help"}} {
		err = cmd.Run(ctx, args)

		if err != nil {
			t.Fatalf("Help for %v: %v", args, err)
		}
	}

	for _, args := range [][]string{nil, {"unknown"}} {
		err = cmd.Run(ctx, args)

		if err == nil || !strings.Contains(err.Error(), warning) {
			t.Fatalf("Expected experimental usage for %v, got %v", args, err)
		}
	}

	err = cmd.Run(ctx, []string{"graph", "-database-uri", "sql://sqlite?dsn=test.db", "repo"})

	if err == nil || !strings.Contains(err.Error(), "iterator sources") {
		t.Fatalf("Expected graph input validation, got %v", err)
	}
}

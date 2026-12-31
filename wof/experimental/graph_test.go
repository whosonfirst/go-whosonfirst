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

	help := [][]string{{"-h"}, {"graph", "--help"}, {"validate-relationships", "--help"}}

	for _, args := range help {
		err = cmd.Run(ctx, args)

		if err != nil {
			t.Fatalf("Help for %v: %v", args, err)
		}
	}

	invalid := [][]string{nil, {"unknown"}}

	for _, args := range invalid {
		err = cmd.Run(ctx, args)

		if err == nil {
			t.Fatalf("Expected an error for %v", args)
		}

		message := err.Error()

		if !strings.Contains(message, warning) {
			t.Fatalf("Expected experimental usage for %v, got %v", args, err)
		}
	}

	err = cmd.Run(ctx, []string{"graph", "-database-uri", "sql://sqlite?dsn=test.db", "repo"})

	if err == nil {
		t.Fatal("Expected missing graph sources to be rejected")
	}

	message := err.Error()

	if !strings.Contains(message, "iterator sources") {
		t.Fatalf("Expected graph input validation, got %v", err)
	}

	args := []string{"validate-relationships", "-check", "lineage_multiple_heads", "repo"}
	err = cmd.Run(ctx, args)

	if err == nil {
		t.Fatal("Expected unconfigured lineage check to be rejected")
	}

	message = err.Error()

	if !strings.Contains(message, "Unknown relationship check") {
		t.Fatalf("Expected unconfigured lineage check to be rejected, got %v", err)
	}
}

package placetypes

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
)

// run runs the command with 'args' and returns what it wrote to STDOUT.
func run(t *testing.T, args ...string) string {

	t.Helper()

	r, w, err := os.Pipe()

	if err != nil {
		t.Fatalf("Failed to create pipe, %v", err)
	}

	stdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = stdout }()

	err = (&PlacetypesCommand{}).Run(context.Background(), args)
	w.Close()

	if err != nil {
		t.Fatalf("Failed to run %v, %v", args, err)
	}

	out, err := io.ReadAll(r)

	if err != nil {
		t.Fatalf("Failed to read output, %v", err)
	}

	return string(out)
}

func TestPlacetypesCommand(t *testing.T) {

	out := run(t, "is-valid", "locality", "nope")

	if out != "locality\ttrue\nnope\tfalse\n" {
		t.Fatalf("Unexpected is-valid output, %q", out)
	}

	all := run(t, "children", "country")

	filtered := run(t, "children", "-role", "common", "country")

	if filtered == "" || len(filtered) >= len(all) {
		t.Fatalf("Unexpected filtered children, %q (all: %q)", filtered, all)
	}

	// Filtering must not change the children which are cached by the placetypes package
	if again := run(t, "children", "country"); again != all {
		t.Fatalf("Unexpected children after filtering, %q (before: %q)", again, all)
	}

	// Descendants of any role are listed by default, not only "common" ones
	if out := run(t, "descendants", "locality"); !strings.Contains(out, "venue\n") {
		t.Fatalf("Unexpected descendants, %q", out)
	}

	// Ancestors of any role are listed by default too
	if out := run(t, "ancestors", "venue"); !strings.Contains(out, "building\n") {
		t.Fatalf("Unexpected ancestors, %q", out)
	}

	for _, name := range strings.Fields(run(t, "list")) {
		run(t, "ancestors", name)
		run(t, "descendants", name)
	}
}

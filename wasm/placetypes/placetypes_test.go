package placetypes

import (
	"strings"
	"testing"
)

func TestRelatives(t *testing.T) {

	enc, err := Ancestors("region", nil)

	if err != nil {
		t.Fatalf("Failed to derive ancestors, %v", err)
	}

	if !strings.Contains(string(enc), `"name":"country"`) {
		t.Fatalf("Unexpected ancestors, %s", enc)
	}

	// With the default roles the ancestors include country; with only the "optional" role they don't
	enc, err = Ancestors("region", []string{"optional"})

	if err != nil {
		t.Fatalf("Failed to derive ancestors for role, %v", err)
	}

	if strings.Contains(string(enc), `"name":"country"`) {
		t.Fatalf("Expected a single role to be applied, %s", enc)
	}

	_, err = Children("bogus")

	if err == nil {
		t.Fatal("Expected an error for an unknown placetype")
	}
}

package travel

import (
	"context"
	"strings"
	"testing"
)

func TestTravelCommandErrors(t *testing.T) {

	tests := []struct {
		args     []string
		expected string
	}{
		{[]string{}, "Missing travel command"},
		{[]string{"nope"}, "Invalid travel command"},
		{[]string{"id", "1"}, "-source"},
	}

	for _, tt := range tests {

		err := (&TravelCommand{}).Run(context.Background(), tt.args)

		if err == nil || !strings.Contains(err.Error(), tt.expected) {
			t.Fatalf("Unexpected error for %v, %v", tt.args, err)
		}
	}
}

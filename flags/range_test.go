package flags

import "testing"

func TestFloat64RangeFlag(t *testing.T) {

	fl := NewFloat64RangeFlag(10, 20)

	inside := NewFloat64RangeFlag(15, 25)
	above := NewFloat64RangeFlag(30, 40)
	below := NewFloat64RangeFlag(1, 5)

	if !fl.MatchesAny(above, inside) || !fl.MatchesAll(inside) {
		t.Errorf("Expected overlapping range to match")
	}

	if fl.MatchesAny(above, below) || fl.MatchesAll(inside, above) {
		t.Errorf("Expected disjoint ranges not to match")
	}
}

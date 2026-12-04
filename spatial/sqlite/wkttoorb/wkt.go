package wkttoorb

import (
	"strings"

	"github.com/paulmach/orb"
)

// Scan parses the WKT string "s" in to an orb.Geometry.
func Scan(s string) (orb.Geometry, error) {
	p := Parser{NewLexer(strings.NewReader(s))}
	return p.Parse()
}

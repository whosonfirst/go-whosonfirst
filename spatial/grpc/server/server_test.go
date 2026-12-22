package server

import (
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

func TestResponseBounds(t *testing.T) {
	for _, s := range []spr.StandardPlacesResult{
		&spr.WOFStandardPlacesResult{
			MZMinLongitude: -72, MZMinLatitude: 45, MZMaxLongitude: -70, MZMaxLatitude: 49,
			MZLatitude: 47, MZLongitude: -71,
		},
		&spr.WOFAltStandardPlacesResult{
			MZMinLongitude: -72, MZMinLatitude: 45, MZMaxLongitude: -70, MZMaxLatitude: 49,
			MZLatitude: 47, MZLongitude: -71,
		},
	} {
		r := sprResponseToGRPCResponse(s)
		if r.MinLongitude != -72 || r.MinLatitude != 45 || r.MaxLongitude != -70 || r.MaxLatitude != 49 {
			t.Errorf("Incorrect bounds for %T: %v", s, r)
		}
	}
}

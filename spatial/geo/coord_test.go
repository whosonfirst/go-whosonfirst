package geo

import "testing"

func TestNewCoordinateInvalidLongitude(t *testing.T) {

	_, err := NewCoordinate(200, 45)

	if err == nil {
		t.Fatalf("Expected an out of range longitude to be rejected")
	}
}

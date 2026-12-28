package geo

import (
	"testing"
)

func TestNewBoundingBoxInvertedLatitude(t *testing.T) {

	_, err := NewBoundingBox(-10.0, 20.0, 10.0, -20.0)

	if err == nil {
		t.Fatal("Expected an error when min latitude is greater than max latitude")
	}
}

package spr

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/sfomuseum/go-edtf"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/geometry"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// WOFAltStandardPlacesResult is a struct that implements the `StandardPlacesResult` interface for
// Who's On First GeoJSON Feature alternate geometry records.
type WOFAltStandardPlacesResult struct {
	// StandardPlacesResult is embedded to declare the interface; it is left nil.
	StandardPlacesResult `json:"-"`
	// WOFId is the `wof:id` of the record, as a string.
	WOFId string `json:"wof:id"`
	// WOFParentId is the parent ID, which is always -1.
	WOFParentId int64 `json:"wof:parent_id"`
	// WOFName is the generated name, "{id} alt geometry ({source})".
	WOFName string `json:"wof:name"`
	// WOFPlacetype is the placetype, which is always "alt".
	WOFPlacetype string `json:"wof:placetype"`
	// MZLatitude is the latitude of the midpoint of the geometry's bounding box.
	MZLatitude float64 `json:"mz:latitude"`
	// MZLongitude is the longitude of the midpoint of the geometry's bounding box.
	MZLongitude float64 `json:"mz:longitude"`
	// MZMinLatitude is the minimum latitude of the geometry's bounding box.
	MZMinLatitude float64 `json:"mz:min_latitude"`
	// MZMinLongitude is the minimum longitude of the geometry's bounding box.
	MZMinLongitude float64 `json:"mz:min_longitude"`
	// MZMaxLatitude is the maximum latitude of the geometry's bounding box.
	MZMaxLatitude float64 `json:"mz:max_latitude"`
	// MZMaxLongitude is the maximum longitude of the geometry's bounding box.
	MZMaxLongitude float64 `json:"mz:max_longitude"`
	// WOFPath is the relative path of the alternate geometry record.
	WOFPath string `json:"wof:path"`
	// WOFRepo is the `wof:repo` repository name of the record.
	WOFRepo string `json:"wof:repo"`
}

// WhosOnFirstAltSPR derives a new `WOFAltStandardPlacesResult` instance from the alternate geometry GeoJSON Feature 'f'.
// The placetype is "alt", the parent ID is -1 and the centroid is the midpoint of the geometry's bounding box.
func WhosOnFirstAltSPR(f []byte) (StandardPlacesResult, error) {

	id, err := properties.Id(f)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive ID, %w", err)
	}

	source, err := properties.Source(f)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive source, %w", err)
	}

	name := fmt.Sprintf("%d alt geometry (%s)", id, source)

	alt_label, err := properties.AltLabel(f)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive alt label, %w", err)
	}

	label_parts := strings.Split(alt_label, "-")

	if len(label_parts) == 0 {
		return nil, fmt.Errorf("Invalid src:alt_label property")
	}

	alt_geom := &uri.AltGeom{
		Source: label_parts[0],
	}

	if len(label_parts) >= 2 {
		alt_geom.Function = label_parts[1]
	}

	if len(label_parts) >= 3 {
		alt_geom.Extras = label_parts[2:]
	}

	uri_args := &uri.URIArgs{
		IsAlternate: true,
		AltGeom:     alt_geom,
	}

	rel_path, err := uri.Id2RelPath(id, uri_args)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive path for %d, %w", id, err)
	}

	repo, err := properties.Repo(f)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive repo, %w", err)
	}

	geojson_geom, err := geometry.Geometry(f)

	if err != nil {
		return nil, err
	}

	orb_geom := geojson_geom.Geometry()
	mbr := orb_geom.Bound()

	lat := mbr.Min.Y() + ((mbr.Max.Y() - mbr.Min.Y()) / 2.0)
	lon := mbr.Min.X() + ((mbr.Max.X() - mbr.Min.X()) / 2.0)

	str_id := strconv.FormatInt(id, 10)

	spr := WOFAltStandardPlacesResult{
		WOFId:          str_id,
		WOFParentId:    -1,
		WOFPlacetype:   "alt",
		WOFName:        name,
		MZLatitude:     lat,
		MZLongitude:    lon,
		MZMinLatitude:  mbr.Min.Y(),
		MZMinLongitude: mbr.Min.X(),
		MZMaxLatitude:  mbr.Max.Y(),
		MZMaxLongitude: mbr.Max.X(),
		WOFPath:        rel_path,
		WOFRepo:        repo,
	}

	return &spr, nil
}

// Id returns the wof:id as a string.
func (spr *WOFAltStandardPlacesResult) Id() string {
	return spr.WOFId
}

// ParentId always returns "-1".
func (spr *WOFAltStandardPlacesResult) ParentId() string {
	return "-1"
}

// Name returns the generated name, "{id} alt geometry ({source})".
func (spr *WOFAltStandardPlacesResult) Name() string {
	return spr.WOFName
}

// Placetype returns "alt".
func (spr *WOFAltStandardPlacesResult) Placetype() string {
	return spr.WOFPlacetype
}

// Country always returns "XX".
func (spr *WOFAltStandardPlacesResult) Country() string {
	return "XX"
}

// Repo returns the wof:repo.
func (spr *WOFAltStandardPlacesResult) Repo() string {
	return spr.WOFRepo
}

// Path returns the relative path of the alternate geometry record.
func (spr *WOFAltStandardPlacesResult) Path() string {
	return spr.WOFPath
}

// URI always returns an empty string.
func (spr *WOFAltStandardPlacesResult) URI() string {
	return ""
}

// Latitude returns the latitude of the midpoint of the geometry's bounding box.
func (spr *WOFAltStandardPlacesResult) Latitude() float64 {
	return spr.MZLatitude
}

// Longitude returns the longitude of the midpoint of the geometry's bounding box.
func (spr *WOFAltStandardPlacesResult) Longitude() float64 {
	return spr.MZLongitude
}

// MinLatitude returns the minimum latitude of the geometry's bounding box.
func (spr *WOFAltStandardPlacesResult) MinLatitude() float64 {
	return spr.MZMinLatitude
}

// MinLongitude returns the minimum longitude of the geometry's bounding box.
func (spr *WOFAltStandardPlacesResult) MinLongitude() float64 {
	return spr.MZMinLongitude
}

// MaxLatitude returns the maximum latitude of the geometry's bounding box.
func (spr *WOFAltStandardPlacesResult) MaxLatitude() float64 {
	return spr.MZMaxLatitude
}

// MaxLongitude returns the maximum longitude of the geometry's bounding box.
func (spr *WOFAltStandardPlacesResult) MaxLongitude() float64 {
	return spr.MZMaxLongitude
}

// Inception always returns nil.
func (spr *WOFAltStandardPlacesResult) Inception() *edtf.EDTFDate {
	return nil
}

// Cessation always returns nil.
func (spr *WOFAltStandardPlacesResult) Cessation() *edtf.EDTFDate {
	return nil
}

// IsCurrent always returns the unknown (-1) existential flag.
func (spr *WOFAltStandardPlacesResult) IsCurrent() flags.ExistentialFlag {
	return existentialFlag(-1)
}

// IsCeased always returns the unknown (-1) existential flag.
func (spr *WOFAltStandardPlacesResult) IsCeased() flags.ExistentialFlag {
	return existentialFlag(-1)
}

// IsDeprecated always returns the unknown (-1) existential flag.
func (spr *WOFAltStandardPlacesResult) IsDeprecated() flags.ExistentialFlag {
	return existentialFlag(-1)
}

// IsSuperseded always returns the unknown (-1) existential flag.
func (spr *WOFAltStandardPlacesResult) IsSuperseded() flags.ExistentialFlag {
	return existentialFlag(-1)
}

// IsSuperseding always returns the unknown (-1) existential flag.
func (spr *WOFAltStandardPlacesResult) IsSuperseding() flags.ExistentialFlag {
	return existentialFlag(-1)
}

// SupersededBy always returns an empty list.
func (spr *WOFAltStandardPlacesResult) SupersededBy() []int64 {
	return []int64{}
}

// Supersedes always returns an empty list.
func (spr *WOFAltStandardPlacesResult) Supersedes() []int64 {
	return []int64{}
}

// BelongsTo always returns an empty list.
func (spr *WOFAltStandardPlacesResult) BelongsTo() []int64 {
	return []int64{}
}

// LastModified always returns -1.
func (spr *WOFAltStandardPlacesResult) LastModified() int64 {
	return -1
}

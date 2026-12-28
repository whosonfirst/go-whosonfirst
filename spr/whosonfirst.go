package spr

import (
	"fmt"
	"strconv"

	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/parser"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/geometry"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
	"github.com/whosonfirst/go-whosonfirst/v5/flags/existential"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// It would be nice to be able to omit zero-length arrays (wof:belongsto, etc)
// but apparently it's harder than you think...
// https://github.com/golang/go/issues/45669
// https://github.com/golang/go/issues/22480

// WOFStandardPlacesResult is a struct that implements the `StandardPlacesResult` interface for
// Who's On First GeoJSON Feature records.
type WOFStandardPlacesResult struct {
	// StandardPlacesResult is embedded to declare the interface; it is left nil.
	StandardPlacesResult `json:"-"`
	// EDTFInception is the `edtf:inception` date string.
	EDTFInception string `json:"edtf:inception"`
	// EDTFCessation is the `edtf:cessation` date string.
	EDTFCessation string `json:"edtf:cessation"`
	// WOFId is the `wof:id` of the record.
	WOFId int64 `json:"wof:id"`
	// WOFParentId is the `wof:parent_id` of the record.
	WOFParentId int64 `json:"wof:parent_id"`
	// WOFName is the `wof:name` of the record.
	WOFName string `json:"wof:name"`
	// WOFPlacetype is the `wof:placetype` of the record.
	WOFPlacetype string `json:"wof:placetype"`
	// WOFCountry is the `wof:country` code of the record.
	WOFCountry string `json:"wof:country"`
	// WOFRepo is the `wof:repo` repository name of the record.
	WOFRepo string `json:"wof:repo"`
	// WOFPath is the relative path of the record.
	WOFPath string `json:"wof:path"`
	// WOFSupersededBy is the list of IDs that supersede the record.
	WOFSupersededBy []int64 `json:"wof:superseded_by"`
	// WOFSupersedes is the list of IDs that the record supersedes.
	WOFSupersedes []int64 `json:"wof:supersedes"`
	// WOFBelongsTo is the list of ancestor IDs of the record.
	WOFBelongsTo []int64 `json:"wof:belongsto"`
	// MZURI is the https://data.whosonfirst.org URL of the record.
	MZURI string `json:"mz:uri"`
	// MZLatitude is the latitude of the record's centroid.
	MZLatitude float64 `json:"mz:latitude"`
	// MZLongitude is the longitude of the record's centroid.
	MZLongitude float64 `json:"mz:longitude"`
	// MZMinLatitude is the minimum latitude of the geometry's bounding box.
	MZMinLatitude float64 `json:"mz:min_latitude"`
	// MZMinLongitude is the minimum longitude of the geometry's bounding box.
	MZMinLongitude float64 `json:"mz:min_longitude"`
	// MZMaxLatitude is the maximum latitude of the geometry's bounding box.
	MZMaxLatitude float64 `json:"mz:max_latitude"`
	// MZMaxLongitude is the maximum longitude of the geometry's bounding box.
	MZMaxLongitude float64 `json:"mz:max_longitude"`
	// MZIsCurrent is the `mz:is_current` existential flag value (1, 0 or -1).
	MZIsCurrent int64 `json:"mz:is_current"`
	// MZIsCeased is the `mz:is_ceased` existential flag value (1, 0 or -1).
	MZIsCeased int64 `json:"mz:is_ceased"`
	// MZIsDeprecated is the `mz:is_deprecated` existential flag value (1, 0 or -1).
	MZIsDeprecated int64 `json:"mz:is_deprecated"`
	// MZIsSuperseded is the `mz:is_superseded` existential flag value (1, 0 or -1).
	MZIsSuperseded int64 `json:"mz:is_superseded"`
	// MZIsSuperseding is the `mz:is_superseding` existential flag value (1, 0 or -1).
	MZIsSuperseding int64 `json:"mz:is_superseding"`
	// WOFLastModified is the `wof:lastmodified` Unix timestamp.
	WOFLastModified int64 `json:"wof:lastmodified"`
}

// WhosOnFirstSPR derives a new `WOFStandardPlacesResult` instance from the Who's On First GeoJSON Feature 'f'.
// Deprecated EDTF date strings are replaced with their current equivalents. It returns an error if 'f' is an
// alternate geometry or required properties are missing or invalid.
func WhosOnFirstSPR(f []byte) (StandardPlacesResult, error) {

	if alt.IsAlt(f) {
		return nil, fmt.Errorf("Can not create SPR for alternate geometry")
	}

	id, err := properties.Id(f)

	if err != nil {
		return nil, err
	}

	parent_id, err := properties.ParentId(f)

	if err != nil {
		return nil, err
	}

	name, err := properties.Name(f)

	if err != nil {
		return nil, err
	}

	placetype, err := properties.Placetype(f)

	if err != nil {
		return nil, err
	}

	country := properties.Country(f)

	repo, err := properties.Repo(f)

	if err != nil {
		return nil, err
	}

	inception := properties.Inception(f)
	cessation := properties.Cessation(f)

	// See this: We're accounting for all the pre-2019 EDTF spec
	// inception but mostly cessation strings by silently swapping
	// them out (20210321/straup)

	_, err = parser.ParseString(inception)

	if err != nil {

		if !edtf.IsDeprecated(inception) {
			return nil, err
		}

		replacement, err := edtf.ReplaceDeprecated(inception)

		if err != nil {
			return nil, err
		}

		inception = replacement
	}

	_, err = parser.ParseString(cessation)

	if err != nil {

		if !edtf.IsDeprecated(cessation) {
			return nil, err
		}

		replacement, err := edtf.ReplaceDeprecated(cessation)

		if err != nil {
			return nil, err
		}

		cessation = replacement
	}

	path, err := uri.Id2RelPath(id)

	if err != nil {
		return nil, err
	}

	uri, err := uri.Id2AbsPath("https://data.whosonfirst.org", id)

	if err != nil {
		return nil, err
	}

	is_current, err := properties.IsCurrent(f)

	if err != nil {
		return nil, err
	}

	is_ceased, err := properties.IsCeased(f)

	if err != nil {
		return nil, err
	}

	is_deprecated, err := properties.IsDeprecated(f)

	if err != nil {
		return nil, err
	}

	is_superseded, err := properties.IsSuperseded(f)

	if err != nil {
		return nil, err
	}

	is_superseding, err := properties.IsSuperseding(f)

	if err != nil {
		return nil, err
	}

	centroid, _, err := properties.Centroid(f)

	if err != nil {
		return nil, err
	}

	geojson_geom, err := geometry.Geometry(f)

	if err != nil {
		return nil, err
	}

	orb_geom := geojson_geom.Geometry()
	mbr := orb_geom.Bound()

	superseded_by := properties.SupersededBy(f)
	supersedes := properties.Supersedes(f)

	belongsto := properties.BelongsTo(f)

	lastmod := properties.LastModified(f)

	spr := WOFStandardPlacesResult{
		WOFId:           id,
		WOFParentId:     parent_id,
		WOFPlacetype:    placetype,
		WOFName:         name,
		WOFCountry:      country,
		WOFRepo:         repo,
		WOFPath:         path,
		WOFSupersedes:   supersedes,
		WOFSupersededBy: superseded_by,
		WOFBelongsTo:    belongsto,
		EDTFInception:   inception,
		EDTFCessation:   cessation,
		MZURI:           uri,
		MZLatitude:      centroid.Y(),
		MZLongitude:     centroid.X(),
		MZMinLatitude:   mbr.Min.Y(),
		MZMinLongitude:  mbr.Min.X(),
		MZMaxLatitude:   mbr.Max.Y(),
		MZMaxLongitude:  mbr.Max.X(),
		MZIsCurrent:     is_current.Flag(),
		MZIsCeased:      is_ceased.Flag(),
		MZIsDeprecated:  is_deprecated.Flag(),
		MZIsSuperseded:  is_superseded.Flag(),
		MZIsSuperseding: is_superseding.Flag(),
		WOFLastModified: lastmod,
	}

	return &spr, nil

}

// Id returns the wof:id as a string.
func (spr *WOFStandardPlacesResult) Id() string {
	return strconv.FormatInt(spr.WOFId, 10)
}

// ParentId returns the wof:parent_id as a string.
func (spr *WOFStandardPlacesResult) ParentId() string {
	return strconv.FormatInt(spr.WOFParentId, 10)
}

// Name returns the wof:name.
func (spr *WOFStandardPlacesResult) Name() string {
	return spr.WOFName
}

// Inception returns the parsed edtf:inception date, or nil if it can not be parsed.
func (spr *WOFStandardPlacesResult) Inception() *edtf.EDTFDate {
	return spr.edtfDate(spr.EDTFInception)
}

// Cessation returns the parsed edtf:cessation date, or nil if it can not be parsed.
func (spr *WOFStandardPlacesResult) Cessation() *edtf.EDTFDate {
	return spr.edtfDate(spr.EDTFCessation)
}

// edtfDate parses edtf_str, returning nil if it can not be parsed.
func (spr *WOFStandardPlacesResult) edtfDate(edtf_str string) *edtf.EDTFDate {

	d, err := parser.ParseString(edtf_str)

	if err != nil {
		return nil
	}

	return d
}

// Placetype returns the wof:placetype.
func (spr *WOFStandardPlacesResult) Placetype() string {
	return spr.WOFPlacetype
}

// Country returns the wof:country.
func (spr *WOFStandardPlacesResult) Country() string {
	return spr.WOFCountry
}

// Repo returns the wof:repo.
func (spr *WOFStandardPlacesResult) Repo() string {
	return spr.WOFRepo
}

// Path returns the relative path of the record.
func (spr *WOFStandardPlacesResult) Path() string {
	return spr.WOFPath
}

// URI returns the https://data.whosonfirst.org URL of the record.
func (spr *WOFStandardPlacesResult) URI() string {
	return spr.MZURI
}

// Latitude returns the latitude of the record's centroid.
func (spr *WOFStandardPlacesResult) Latitude() float64 {
	return spr.MZLatitude
}

// Longitude returns the longitude of the record's centroid.
func (spr *WOFStandardPlacesResult) Longitude() float64 {
	return spr.MZLongitude
}

// MinLatitude returns the minimum latitude of the geometry's bounding box.
func (spr *WOFStandardPlacesResult) MinLatitude() float64 {
	return spr.MZMinLatitude
}

// MinLongitude returns the minimum longitude of the geometry's bounding box.
func (spr *WOFStandardPlacesResult) MinLongitude() float64 {
	return spr.MZMinLongitude
}

// MaxLatitude returns the maximum latitude of the geometry's bounding box.
func (spr *WOFStandardPlacesResult) MaxLatitude() float64 {
	return spr.MZMaxLatitude
}

// MaxLongitude returns the maximum longitude of the geometry's bounding box.
func (spr *WOFStandardPlacesResult) MaxLongitude() float64 {
	return spr.MZMaxLongitude
}

// IsCurrent returns the mz:is_current existential flag.
func (spr *WOFStandardPlacesResult) IsCurrent() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsCurrent)
}

// IsCeased returns the mz:is_ceased existential flag.
func (spr *WOFStandardPlacesResult) IsCeased() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsCeased)
}

// IsDeprecated returns the mz:is_deprecated existential flag.
func (spr *WOFStandardPlacesResult) IsDeprecated() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsDeprecated)
}

// IsSuperseded returns the mz:is_superseded existential flag.
func (spr *WOFStandardPlacesResult) IsSuperseded() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsSuperseded)
}

// IsSuperseding returns the mz:is_superseding existential flag.
func (spr *WOFStandardPlacesResult) IsSuperseding() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsSuperseding)
}

// SupersededBy returns the wof:superseded_by IDs.
func (spr *WOFStandardPlacesResult) SupersededBy() []int64 {
	return spr.WOFSupersededBy
}

// Supersedes returns the wof:supersedes IDs.
func (spr *WOFStandardPlacesResult) Supersedes() []int64 {
	return spr.WOFSupersedes
}

// BelongsTo returns the wof:belongsto IDs.
func (spr *WOFStandardPlacesResult) BelongsTo() []int64 {
	return spr.WOFBelongsTo
}

// LastModified returns the wof:lastmodified timestamp.
func (spr *WOFStandardPlacesResult) LastModified() int64 {
	return spr.WOFLastModified
}

// existentialFlag returns the `flags.ExistentialFlag` for i; values other than 0 and 1 yield the unknown (-1) flag.
//
// we're going to assume that this won't fail since we already go through
// the process of instantiating `flags.ExistentialFlag` thingies in WhosOnFirstSPR()
// if we need to we'll just cache those instances in the `spr *WOFStandardPlacesResult`
// thingy (and omit them from the JSON output) but today that is unnecessary
// (20170816/thisisaaronland)
func existentialFlag(i int64) flags.ExistentialFlag {
	fl, _ := existential.NewKnownUnknownFlag(i)
	return fl
}

package placetypes

// WOFPlacetypeRecord is a struct that maps to the JSON record files
// for individual placetypes in the `whosonfirst-placetypes` repo. Note that as of
// this writing it does not account for BCP-47 name: properties.
//
// This needs to be renamed to "Record" either at a /v1 or a v2 release. Either
// way it will be a breaking change. Doing it v2 (even if there is no explicit v1 release)
// might be "cleaner"...
type WOFPlacetypeRecord struct {
	// Id is the unique numeric ID of the placetype.
	Id int64 `json:"wof:id"`
	// Name is the name of the placetype.
	Name string `json:"wof:name"`
	// Role is the role of the placetype.
	Role string `json:"wof:role"`
	// Parent is the list of names of the placetype's direct parents.
	Parent []string `json:"wof:parent"`
	// Concordances is the set of equivalent identifiers in other sources, keyed by source.
	Concordances map[string]string `json:"wof:concordances"`
}

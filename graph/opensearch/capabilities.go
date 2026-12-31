package opensearch

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strconv"

	"github.com/opensearch-project/opensearch-go/v4/opensearchapi"
	"github.com/tidwall/gjson"
)

// Capabilities describes the mappings observed when the database was opened.
// SchemaVersion is zero when the index does not declare a version.
type Capabilities struct {
	SchemaVersion       int
	PrincipalField      bool
	HierarchyIDs        bool
	HierarchyPaths      []string
	NumericIDs          bool
	NumericParentIDs    bool
	NumericSupersedes   bool
	NumericSupersededBy bool
}

// Capabilities returns a copy of the cached index capabilities.
func (db *Database) Capabilities() Capabilities {

	caps := db.caps
	caps.HierarchyPaths = slices.Clone(caps.HierarchyPaths)
	return caps
}

func (db *Database) inspect(ctx context.Context) error {

	if ctx.Err() != nil {
		return ctx.Err()
	}

	rsp, err := db.client.Indices.Mapping.Get(ctx, &opensearchapi.MappingGetReq{Indices: []string{db.index}})

	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return fmt.Errorf("Failed to inspect mappings for %s, %w", db.index, err)
	}
	if len(rsp.GetIndices()) != 1 {
		return fmt.Errorf("Expected %s to resolve to one index", db.index)
	}

	for _, index := range rsp.GetIndices() {
		err = db.configure(gjson.ParseBytes(index.Mappings))
		if err != nil {
			return fmt.Errorf("Incompatible graph index %s, %w", db.index, err)
		}
	}

	if !db.caps.PrincipalField {
		return nil
	}

	// An empty array has no indexed value, so hierarchy_ids cannot serve
	// as a migration marker. Every v5 document has the boolean marker.
	missing := clause{"bool": clause{"must_not": exists("graph_is_principal")}}
	count, err := db.count(ctx, missing)

	if err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("Found %d documents without graph_is_principal; reindex with schema=v5", count)
	}

	return nil
}

func disabled(field gjson.Result, key string) bool {

	value := field.Get(key)
	return value.Exists() && !value.Bool()
}

func integerField(field gjson.Result) bool {

	switch field.Get("type").String() {
	case "long", "integer", "short", "byte":
		return !disabled(field, "index") && !field.Get("ignore_malformed").Bool() && !field.Get("null_value").Exists()
	}
	return false
}

// Dynamic string mappings commonly expose an exact .keyword subfield.
func keywordPath(path string, field gjson.Result) (string, error) {

	if field.Get("type").String() == "text" {
		field = field.Get("fields.keyword")
		path += ".keyword"
	}

	limit := field.Get("ignore_above")
	if field.Get("type").String() != "keyword" || disabled(field, "index") ||
		field.Get("normalizer").Exists() || field.Get("null_value").Exists() || (limit.Exists() && limit.Int() < 20) {
		return "", fmt.Errorf("Expected an indexed exact keyword for %s", path)
	}
	return path, nil
}

func checkSource(mapping gjson.Result) error {

	if disabled(mapping, "_source.enabled") {
		return fmt.Errorf("Graph queries require _source")
	}
	includes := mapping.Get("_source.includes").Array()
	excludes := mapping.Get("_source.excludes").Array()
	for _, name := range []string{"wof:id", "wof:parent_id", "wof:hierarchy", "wof:belongsto", "wof:supersedes", "wof:superseded_by"} {
		included := len(includes) == 0
		for _, pattern := range includes {
			match, err := path.Match(pattern.String(), name)
			if err != nil {
				return fmt.Errorf("Invalid _source include, %w", err)
			}
			included = included || match
		}
		for _, pattern := range excludes {
			match, err := path.Match(pattern.String(), name)
			if err != nil {
				return fmt.Errorf("Invalid _source exclusion, %w", err)
			}
			if match {
				included = false
			}
		}
		if !included {
			return fmt.Errorf("Graph field %s excluded from _source", name)
		}
	}
	return nil
}

func (db *Database) configure(mapping gjson.Result) error {

	fields := mapping.Get("properties").Map()
	caps := &db.caps
	caps.SchemaVersion = int(mapping.Get("_meta.version").Int())
	caps.NumericIDs = integerField(fields["wof:id"])
	caps.PrincipalField = fields["graph_is_principal"].Exists()
	caps.HierarchyIDs = fields["hierarchy_ids"].Exists()
	db.keywords = make(map[string]string)

	err := checkSource(mapping)
	if err != nil {
		return err
	}
	if !caps.NumericIDs || disabled(fields["wof:id"], "doc_values") {
		return fmt.Errorf("Expected a sortable integer wof:id")
	}
	if caps.PrincipalField != caps.HierarchyIDs || (caps.SchemaVersion == 5 && !caps.PrincipalField) {
		return fmt.Errorf("Incomplete graph mappings: expected graph_is_principal and hierarchy_ids together")
	}
	if caps.PrincipalField {
		marker := fields["graph_is_principal"]
		if marker.Get("type").String() != "boolean" || disabled(marker, "index") || marker.Get("null_value").Exists() || !integerField(fields["hierarchy_ids"]) {
			return fmt.Errorf("Expected indexed boolean graph_is_principal and integer hierarchy_ids")
		}
		db.principal = term("graph_is_principal", true)
	} else {
		var exclude []clause
		for _, name := range []string{"src:alt_label", "wof:alt_label"} {
			field := fields[name]
			if !field.Exists() {
				continue
			}
			if disabled(field, "index") || field.Get("ignore_above").Exists() {
				return fmt.Errorf("Expected fully indexed alternate labels for %s", name)
			}
			path, err := keywordPath(name, field)

			if err != nil {
				return err
			}
			// Test existence on the original field so long labels omitted
			// from a dynamic keyword subfield still count as alternates.
			exclude = append(exclude, clause{"bool": clause{
				"filter": []clause{exists(name)}, "must_not": term(path, ""),
			}})
		}
		if len(exclude) != 0 {
			db.principal = clause{"bool": clause{"must_not": exclude}}
		}
	}

	for name, numeric := range map[string]*bool{
		"wof:parent_id":     &caps.NumericParentIDs,
		"wof:supersedes":    &caps.NumericSupersedes,
		"wof:superseded_by": &caps.NumericSupersededBy,
	} {
		field := fields[name]
		if !field.Exists() {
			if caps.SchemaVersion == 5 || mapping.Get("dynamic").String() == "false" {
				return fmt.Errorf("Missing relationship mapping %s", name)
			}
			continue
		}
		*numeric = integerField(field)
		if !*numeric {
			path, err := keywordPath(name, field)

			if err != nil {
				return fmt.Errorf("Expected integer or exact keyword mapping for %s, %w", name, err)
			}
			db.keywords[name] = path
		}
	}

	if caps.HierarchyIDs {
		return nil
	}
	hierarchy := fields["wof:hierarchy"]
	if disabled(hierarchy, "enabled") || (hierarchy.Get("type").Exists() && hierarchy.Get("type").String() != "object") ||
		hierarchy.Get("dynamic").String() == "false" || mapping.Get("dynamic").String() == "false" {
		return fmt.Errorf("Expected searchable wof:hierarchy roles or hierarchy_ids")
	}
	for role, field := range hierarchy.Get("properties").Map() {
		path := "wof:hierarchy." + role
		if !integerField(field) {
			keyword, err := keywordPath(path, field)

			if err != nil {
				return err
			}
			db.keywords[path] = keyword
		}
		caps.HierarchyPaths = append(caps.HierarchyPaths, path)
	}
	slices.Sort(caps.HierarchyPaths)
	return nil
}

func exists(field string) clause {

	return clause{"exists": clause{"field": field}}
}

func (db *Database) idTerm(field string, id int64) clause {

	if keyword, ok := db.keywords[field]; ok {
		return term(keyword, strconv.FormatInt(id, 10))
	}
	return term(field, id)
}

package v5

import (
	"encoding/json/v2"
	"io/fs"
	"path"
	"reflect"
	"testing"

	"github.com/tidwall/gjson"
	v2schema "github.com/whosonfirst/go-whosonfirst/v5/database/opensearch/schema/v2"
)

func readSchema(t *testing.T, files fs.FS, name string) gjson.Result {

	t.Helper()
	body, err := fs.ReadFile(files, name)

	if err != nil {
		t.Fatal(err)
	}
	var value map[string]any
	err = json.Unmarshal(body, &value)

	if err != nil {
		t.Fatal(err)
	}
	return gjson.ParseBytes(body)
}

func TestSchemaCompatibility(t *testing.T) {

	settings := readSchema(t, FS, "settings.spelunker.json")
	old_settings := readSchema(t, v2schema.FS, "settings.spelunker.json")
	current := readSchema(t, FS, "mappings.spelunker.json")
	old := readSchema(t, v2schema.FS, "mappings.spelunker.json")
	if !reflect.DeepEqual(settings.Value(), old_settings.Value()) ||
		!reflect.DeepEqual(current.Get("settings").Value(), old.Get("settings").Value()) {
		t.Fatal("Changed v2 index settings or analyzers")
	}

	mapping := current.Get("mappings")
	for key, value := range old.Get("mappings.properties").Map() {
		if !reflect.DeepEqual(mapping.Get("properties").Map()[key].Value(), value.Value()) {
			t.Errorf("Changed v2 mapping for %s", key)
		}
	}
	templates := mapping.Get("dynamic_templates").Array()
	if len(templates) == 0 || !reflect.DeepEqual(mapping.Get("dynamic_templates").Value().([]any)[1:], old.Get("mappings.dynamic_templates").Value()) {
		t.Fatal("Changed v2 dynamic templates")
	}
	role := templates[0].Get("hierarchy_identifiers")
	match, err := path.Match(role.Get("path_match").String(), "wof:hierarchy.gallery_id")
	if err != nil || !match || role.Get("mapping.type").String() != "long" {
		t.Fatal("Expected numeric custom hierarchy roles")
	}
	if mapping.Get("_meta.version").Int() != 5 || !mapping.Get("_meta.capabilities.graph").Bool() {
		t.Fatal("Missing v5 graph metadata")
	}
	for kind, fields := range map[string][]string{
		"long":    {"wof:id", "wof:parent_id", "wof:belongsto", "wof:supersedes", "wof:superseded_by", "hierarchy_ids", "wof:lastmodified", "wof:created", "wof:placetype_id"},
		"byte":    {"mz:is_current", "mz:is_deprecated", "mz:is_ceased"},
		"keyword": {"wof:repo", "wof:country", "wof:placetype_names", "src:alt_label", "wof:alt_label", "geom:type", "src:geom"},
		"boolean": {"graph_is_principal"},
	} {
		for _, field := range fields {
			if mapping.Get("properties."+field+".type").String() != kind {
				t.Errorf("Expected %s to be %s", field, kind)
			}
		}
	}
	for _, event := range []string{"inception", "cessation"} {
		for _, suffix := range []string{"inner_start", "inner_end", "outer_start", "outer_end"} {
			if mapping.Get("properties.date:"+event+"_"+suffix+".type").String() != "long" {
				t.Errorf("Expected numeric %s %s", event, suffix)
			}
		}
	}
}

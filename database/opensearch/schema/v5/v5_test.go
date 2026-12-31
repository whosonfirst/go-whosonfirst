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

	if !reflect.DeepEqual(settings.Value(), old_settings.Value()) {
		t.Fatal("Changed v2 index settings")
	}

	analysis := current.Get("settings")
	old_analysis := old.Get("settings")

	if !reflect.DeepEqual(analysis.Value(), old_analysis.Value()) {
		t.Fatal("Changed v2 analyzers")
	}

	mapping := current.Get("mappings")
	fields := mapping.Get("properties").Map()
	old_fields := old.Get("mappings.properties").Map()

	for key, value := range old_fields {

		field := fields[key]

		if !reflect.DeepEqual(field.Value(), value.Value()) {
			t.Errorf("Changed v2 mapping for %s", key)
		}
	}

	templates := mapping.Get("dynamic_templates").Array()
	old_templates := old.Get("mappings.dynamic_templates").Array()

	if len(templates) != len(old_templates)+1 {
		t.Fatal("Expected one additional hierarchy template")
	}

	for i, previous := range old_templates {

		template := templates[i+1]

		if !reflect.DeepEqual(template.Value(), previous.Value()) {
			t.Errorf("Changed v2 dynamic template %d", i)
		}
	}

	role := templates[0].Get("hierarchy_identifiers")
	pattern := role.Get("path_match").String()
	match, err := path.Match(pattern, "wof:hierarchy.gallery_id")

	if err != nil {
		t.Fatal(err)
	}

	kind := role.Get("mapping.type").String()

	if !match || kind != "long" {
		t.Fatal("Expected numeric custom hierarchy roles")
	}
}

func TestGraphFields(t *testing.T) {

	schema := readSchema(t, FS, "mappings.spelunker.json")
	mapping := schema.Get("mappings")
	version := mapping.Get("_meta.version")
	graph := mapping.Get("_meta.capabilities.graph")

	if version.Int() != 5 || !graph.Bool() {
		t.Fatal("Missing v5 graph metadata")
	}

	expected := map[string][]string{
		"long": {
			"wof:id", "wof:parent_id", "wof:belongsto",
			"wof:supersedes", "wof:superseded_by", "hierarchy_ids",
			"wof:lastmodified", "wof:created", "wof:placetype_id",
		},
		"byte": {
			"mz:is_current", "mz:is_deprecated", "mz:is_ceased",
			"mz:is_superseded", "mz:is_superseding", "mz:is_alt",
		},
		"keyword": {
			"wof:repo", "wof:country", "wof:placetype_names",
			"src:alt_label", "wof:alt_label", "alt_label", "geom:type", "src:geom",
		},
		"boolean": {"graph_is_principal"},
	}

	for kind, fields := range expected {

		for _, field := range fields {

			key := "properties." + field + ".type"
			actual := mapping.Get(key)

			if actual.String() != kind {
				t.Errorf("Expected %s to be %s", field, kind)
			}
		}
	}

	aliases := []string{"is_ceased", "is_superseded", "is_superseding", "is_alt"}

	for _, name := range aliases {

		alias := mapping.Get("properties.wof:" + name)
		kind := alias.Get("type")
		target := alias.Get("path")

		if kind.String() != "alias" || target.String() != "mz:"+name {
			t.Errorf("Invalid alias for wof:%s", name)
		}
	}

	events := []string{"inception", "cessation"}
	suffixes := []string{"inner_start", "inner_end", "outer_start", "outer_end"}

	for _, event := range events {

		for _, suffix := range suffixes {

			key := "properties.date:" + event + "_" + suffix + ".type"
			actual := mapping.Get(key)

			if actual.String() != "long" {
				t.Errorf("Expected numeric %s %s", event, suffix)
			}
		}
	}
}

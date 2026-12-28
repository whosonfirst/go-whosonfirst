package export

import (
	"context"
	"testing"

	"github.com/tidwall/gjson"
	wof_properties "github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

func TestEnsureProperties(t *testing.T) {

	ctx := context.Background()
	body := []byte(`{"type":"Feature","properties":{"wof:name":"Existing"}}`)

	to_ensure := map[string]any{
		"properties.wof:name":    "Replaced",
		"properties.wof:country": "US",
	}

	got, err := EnsureProperties(ctx, body, to_ensure)

	if err != nil {
		t.Fatal(err)
	}

	name := gjson.GetBytes(got, "properties.wof:name").String()

	if name != "Existing" {
		t.Fatalf("expected existing wof:name to be preserved, got %q", name)
	}

	country := gjson.GetBytes(got, "properties.wof:country").String()

	if country != "US" {
		t.Fatalf("expected missing wof:country to be set to US, got %q", country)
	}
}

func TestAssignProperties(t *testing.T) {

	ctx := context.Background()
	body := []byte(`{"type":"Feature","properties":{"wof:name":"Old"}}`)

	to_assign := map[string]any{
		"properties.wof:name":    "New",
		"properties.wof:country": "CA",
	}

	got, err := AssignProperties(ctx, body, to_assign)

	if err != nil {
		t.Fatal(err)
	}

	name := gjson.GetBytes(got, "properties.wof:name").String()

	if name != "New" {
		t.Fatalf("expected wof:name New, got %q", name)
	}

	country := gjson.GetBytes(got, "properties.wof:country").String()

	if country != "CA" {
		t.Fatalf("expected wof:country CA, got %q", country)
	}
}

func TestAssignPropertiesIfChanged(t *testing.T) {

	ctx := context.Background()
	body := []byte(`{"type":"Feature","properties":{"wof:name":"Same","wof:lastmodified":100,"wof:hierarchy":[{"region_id":2,"country_id":1}]}}`)

	unchanged_assign := map[string]any{
		"properties.wof:name":                "Same",
		wof_properties.PATH_WOF_LASTMODIFIED: int64(200),
		"properties.wof:hierarchy":           []map[string]int64{{"country_id": 1, "region_id": 2}},
	}

	changed, got, err := AssignPropertiesIfChanged(ctx, body, unchanged_assign)

	if err != nil {
		t.Fatal(err)
	}

	if changed {
		t.Fatalf("expected no change for equal values and wof:lastmodified, got %s", got)
	}

	last_mod := gjson.GetBytes(got, wof_properties.PATH_WOF_LASTMODIFIED).Int()

	if last_mod != 100 {
		t.Fatalf("expected wof:lastmodified to remain 100, got %d", last_mod)
	}

	new_prop_assign := map[string]any{
		"properties.wof:country": "US",
	}

	changed, got, err = AssignPropertiesIfChanged(ctx, body, new_prop_assign)

	if err != nil {
		t.Fatal(err)
	}

	if !changed {
		t.Fatal("expected change when assigning absent property")
	}

	country := gjson.GetBytes(got, "properties.wof:country").String()

	if country != "US" {
		t.Fatalf("expected wof:country US, got %q", country)
	}

	invalid_assign := map[string]any{
		"properties.wof:name": make(chan int),
	}

	_, _, err = AssignPropertiesIfChanged(ctx, body, invalid_assign)

	if err == nil {
		t.Fatal("expected error when marshaling unmarshalable value")
	}
}

func TestRemovePropertiesIfChanged(t *testing.T) {

	ctx := context.Background()
	body := []byte(`{"type":"Feature","properties":{"wof:name":"Keep","foo:bar":"drop"}}`)

	absent := []string{"properties.missing"}
	changed, got, err := RemovePropertiesIfChanged(ctx, body, absent)

	if err != nil {
		t.Fatal(err)
	}

	if changed {
		t.Fatalf("expected no change when removing absent property, got %s", got)
	}

	to_remove := []string{"properties.missing", "properties.foo:bar"}
	changed, got, err = RemovePropertiesIfChanged(ctx, body, to_remove)

	if err != nil {
		t.Fatal(err)
	}

	if !changed {
		t.Fatal("expected change when removing present property")
	}

	foo_bar := gjson.GetBytes(got, "properties.foo:bar")

	if foo_bar.Exists() {
		t.Fatalf("expected foo:bar to be removed, got %s", got)
	}

	name := gjson.GetBytes(got, "properties.wof:name").String()

	if name != "Keep" {
		t.Fatalf("expected wof:name to remain Keep, got %q", name)
	}
}

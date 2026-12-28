package edtf

import (
	"testing"

	"github.com/sfomuseum/go-edtf"
	"github.com/tidwall/gjson"
)

func TestUpdateBytes(t *testing.T) {

	body := []byte(`{"properties":{"edtf:inception":"uuuu","edtf:cessation":"open","edtf:deprecated":"2020-01-01","test:other":"uuuu"}}`)

	changed, new_body, err := UpdateBytes(body)

	if err != nil {
		t.Fatal(err)
	}

	if !changed {
		t.Error("expected changes")
	}

	want := map[string]string{
		"properties.edtf:inception":  edtf.UNKNOWN,
		"properties.edtf:cessation":  edtf.OPEN,
		"properties.edtf:deprecated": "2020-01-01",
		"properties.test:other":      "uuuu",
	}

	for path, v := range want {

		if got := gjson.GetBytes(new_body, path).String(); got != v {
			t.Errorf("%s = %q, want %q", path, got, v)
		}
	}

	changed, _, err = UpdateBytes(new_body)

	if err != nil || changed {
		t.Errorf("second pass: changed=%t err=%v", changed, err)
	}

	_, _, err = UpdateBytes([]byte(`{}`))

	if err == nil {
		t.Error("expected an error for missing properties")
	}
}

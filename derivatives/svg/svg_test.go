package svg

import (
	"bytes"
	"encoding/xml"
	"io"
	"testing"
)

func TestFeatureToSVGEscapesAttributes(t *testing.T) {

	name := `A & B "><script>alert('x')</script>`

	f := []byte(`{"type":"Feature","properties":{"wof:id":1,"wof:name":"A & B \"><script>alert('x')</script>","wof:placetype":"locality","wof:parent_id":-1,"wof:country":"CA","wof:repo":"test","src:geom":"test","geom:latitude":0.5,"geom:longitude":0.5,"geom:bbox":"0,0,1,1"},"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}}`)

	var buf bytes.Buffer

	opts := NewDefaultOptions()
	opts.Writer = &buf
	opts.StyleFunction = NewFillStyleFunction(`red" onload="alert(1) &amp;`)

	err := FeatureToSVG(f, opts)

	if err != nil {
		t.Fatalf("Failed to render SVG, %v", err)
	}

	attrs := make(map[string]string)
	dec := xml.NewDecoder(&buf)

	for {

		tok, err := dec.Token()

		if err == io.EOF {
			break
		}

		if err != nil {
			t.Fatalf("Invalid XML, %v", err)
		}

		el, ok := tok.(xml.StartElement)

		if !ok {
			continue
		}

		if el.Name.Local == "script" {
			t.Fatalf("Injected script element")
		}

		if el.Name.Local == "svg" {
			for _, a := range el.Attr {
				attrs[a.Name.Local] = a.Value
			}
		}
	}

	if attrs["wof:name"] != name && attrs["name"] != name {
		t.Fatalf("Unexpected name, %v", attrs)
	}

	if attrs["style"] != `fill: red" onload="alert(1) &amp;` {
		t.Fatalf("Unexpected style, %s", attrs["style"])
	}

	if _, exists := attrs["onload"]; exists {
		t.Fatalf("Injected onload attribute")
	}
}

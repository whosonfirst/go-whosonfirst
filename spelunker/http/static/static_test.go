package static

import (
	"os/exec"
	"strings"
	"testing"
)

// jsEngine returns a JavaScript interpreter which accepts "-e {SCRIPT}": node or, on macOS, jsc.
func jsEngine() string {

	candidates := []string{
		"node",
		"/System/Library/Frameworks/JavaScriptCore.framework/Versions/A/Helpers/jsc",
	}

	for _, c := range candidates {

		if exec.Command(c, "-e", "1").Run() == nil {
			return c
		}
	}

	return ""
}

// Record data passed to Leaflet tooltips must not be rendered as HTML.
func TestTooltipLabelsAreNotHTML(t *testing.T) {

	engine := jsEngine()

	if engine == "" {
		t.Skip("No JavaScript interpreter available")
	}

	stubs := `
var label = "<img src=x onerror=alert(1)>";
var bound = [];
var layer = {
	addTo: function() {},
	on: function() {},
	bindTooltip: function(content) { bound.push(content); return layer; },
};
var document = { createElement: function() { return { textContent: "" }; } };
var L = {
	geoJson: function() { return layer; },
	circleMarker: function() { return layer; },
};
`

	checks := `
var props = { "lflt:label_text": label };

whosonfirst.spelunker.leaflet.draw_poly({}, { properties: props }, {});
whosonfirst.spelunker.leaflet.handlers.point({})({ properties: props }, { lat: 0, lng: 0 });

if (bound.length != 2) {
	throw new Error("Expected two tooltips, got " + bound.length);
}

bound.forEach(function(el) {
	if (typeof el != "object" || el.textContent != label) {
		throw new Error("Tooltip content is not a text element: " + el);
	}
});
`

	script := []string{stubs}

	for _, name := range []string{"leaflet", "leaflet.handlers"} {

		body, err := FS.ReadFile("javascript/whosonfirst.spelunker." + name + ".js")

		if err != nil {
			t.Fatalf("Failed to read %s, %v", name, err)
		}

		script = append(script, string(body))
	}

	script = append(script, checks)

	out, err := exec.Command(engine, "-e", strings.Join(script, "\n")).CombinedOutput()

	if err != nil {
		t.Fatalf("Script failed, %v: %s", err, out)
	}
}

package svg

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"maps"
	"os"
	"strings"

	geojson_svg "github.com/whosonfirst/go-geojson-svg"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/geometry"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
	"github.com/whosonfirst/go-whosonfirst/v5/spr/util"
)

// StyleFunction returns SVG attributes to apply to the rendering of the Who's On First feature 'f'.
type StyleFunction func(f []byte) (map[string]string, error)

// Options defines options for rendering a feature as SVG.
type Options struct {
	// Width is the maximum width of the SVG output.
	Width float64
	// Height is the maximum height of the SVG output.
	Height float64
	// Mercator indicates whether coordinates are projected using the Mercator projection.
	Mercator bool
	// Writer receives the SVG output.
	Writer io.Writer
	// StyleFunction returns the SVG attributes to apply to a feature.
	StyleFunction StyleFunction
}

// NewDefaultOptions returns Options for a 1024x1024 non-Mercator SVG written to os.Stdout using the default style function.
func NewDefaultOptions() *Options {

	f := NewDefaultStyleFunction()

	opts := Options{
		Width:         1024.0,
		Height:        1024.0,
		Writer:        os.Stdout,
		Mercator:      false,
		StyleFunction: f,
	}

	return &opts
}

// NewDefaultStyleFunction returns a StyleFunction that returns an empty set of attributes.
func NewDefaultStyleFunction() StyleFunction {

	style_func := func(boyd []byte) (map[string]string, error) {
		attrs := make(map[string]string)
		return attrs, nil
	}

	return style_func
}

// NewDopplrStyleFunction returns a StyleFunction that fills a feature with a colour derived from an MD5 hash of its placetype.
func NewDopplrStyleFunction() StyleFunction {

	default_styles := NewDefaultStyleFunction()

	style_func := func(f []byte) (map[string]string, error) {

		attrs, err := default_styles(f)

		if err != nil {
			return nil, err
		}

		pt, err := properties.Placetype(f)

		if err != nil {
			return nil, err
		}

		fill := fmt.Sprintf("fill: %s", str2hex(pt))

		styles := make([]string, 0)
		styles = append(styles, fill)

		attrs["style"] = strings.Join(styles, ";")

		return attrs, nil
	}

	return style_func
}

// NewFillStyleFunction returns a StyleFunction that fills every feature with 'colour' (a CSS colour value).
func NewFillStyleFunction(colour string) StyleFunction {

	default_styles := NewDefaultStyleFunction()

	style_func := func(f []byte) (map[string]string, error) {

		attrs, err := default_styles(f)

		if err != nil {
			return nil, err
		}

		fill := fmt.Sprintf("fill: %s", colour)
		attrs["style"] = fill

		return attrs, nil
	}

	return style_func
}

// FeatureToSVG renders the geometry of the Who's On First feature 'f' as an SVG document written to opts.Writer. The
// output is scaled to fit opts.Width and opts.Height while preserving the geometry's aspect ratio, and is annotated
// with SPR properties, a "wof-{id}" id, a "wof-{placetype}" class and attributes from opts.StyleFunction. Attribute values
// are XML-escaped, so StyleFunction should return unescaped values.
func FeatureToSVG(f []byte, opts *Options) error {

	geom, err := geometry.Geometry(f)

	if err != nil {
		return err
	}

	orb_geom := geom.Geometry()
	mbr := orb_geom.Bound()

	mbr_w := mbr.Max[0] - mbr.Min[0]
	mbr_h := mbr.Max[1] - mbr.Min[1]

	w := opts.Width
	h := opts.Height

	if mbr_w == mbr_h {
		// pass
	} else if mbr_w > mbr_h {
		h = h * (mbr_h / mbr_w)
	} else {
		w = w * (mbr_w / mbr_h)
	}

	enc_geom, err := geom.MarshalJSON()

	if err != nil {
		return err
	}

	s := geojson_svg.New()
	s.Mercator = opts.Mercator

	err = s.AddGeometry(string(enc_geom))

	if err != nil {
		return err
	}

	wof_spr, err := spr.WhosOnFirstSPR(f)

	if err != nil {
		return err
	}

	attrs, err := util.SPRToMap(wof_spr)

	if err != nil {
		return err
	}

	style_attrs, err := opts.StyleFunction(f)

	if err != nil {
		return err
	}

	// TO DO: consult this: https://github.com/srwiley/oksvg/blob/master/doc/SVG_Element_List.txt
	/*
		ok := false

		switch k {
		case "id":
			ok = true
		case "class":
			ok = true
		case "style":
			ok = true
		default:
			// pass
		}

		if !ok {
			msg := fmt.Sprintf("Invalid style attribute '%s'", k)
			return errors.New(msg)
		}
	*/
	maps.Copy(attrs, style_attrs)

	attrs["viewBox"] = fmt.Sprintf("0 0 %0.2f %0.2f", w, h)

	wof_id, err := properties.Id(f)

	if err != nil {
		return err
	}

	wof_pt, err := properties.Placetype(f)

	if err != nil {
		return err
	}

	id := fmt.Sprintf("wof-%d", wof_id)
	attrs["id"] = id

	pt := fmt.Sprintf("wof-%s", wof_pt)

	class, _ := attrs["class"]
	class = fmt.Sprintf("%s %s", class, pt)

	attrs["class"] = strings.Trim(class, " ")

	namespaces := map[string]string{
		"xmlns": "http://www.w3.org/2000/svg",
	}

	for k, _ := range attrs {

		parts := strings.Split(k, ":")

		if len(parts) != 2 {
			continue
		}

		prefix := parts[0]

		_, ok := namespaces[prefix]

		if ok {
			continue
		}

		ns := fmt.Sprintf("xmlns:%s", prefix)
		uri := fmt.Sprintf("x-urn:namespaces#%s", prefix)

		namespaces[ns] = uri
	}

	maps.Copy(attrs, namespaces)

	// geojson_svg writes attribute values verbatim so they must be escaped here
	for k, v := range attrs {

		var buf strings.Builder

		err := xml.EscapeText(&buf, []byte(v))

		if err != nil {
			return fmt.Errorf("Failed to escape '%s' attribute, %w", k, err)
		}

		attrs[k] = buf.String()
	}

	s_opts := geojson_svg.WithAttributes(attrs)

	rsp := s.Draw(w, h, s_opts)
	_, err = opts.Writer.Write([]byte(rsp))

	if err != nil {
		return err
	}

	return nil
}

// str2hex returns a "#rrggbb" colour made from the first six hex digits of the MD5 hash of 'text'.
func str2hex(text string) string {

	hasher := md5.New()
	hasher.Write([]byte(text))

	enc := hex.EncodeToString(hasher.Sum(nil))
	code := enc[0:6]

	return fmt.Sprintf("#%s", code)
}

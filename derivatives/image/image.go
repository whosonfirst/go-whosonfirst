package image

import (
	"fmt"
	"image"
	"image/png"
	"io"

	"os"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"github.com/whosonfirst/go-whosonfirst/v5/derivatives/svg"
)

// maxImageDimension is the largest width or height, in pixels, that FeatureToImage will rasterize.
const maxImageDimension = 16384

// Options defines options for rendering a feature as an image.
type Options struct {
	// Width is the maximum width of the rendered image in pixels.
	Width int
	// Height is the maximum height of the rendered image in pixels.
	Height int
	// Writer receives the encoded PNG output.
	Writer io.Writer
	// StyleFunction returns the SVG style properties for a feature.
	StyleFunction svg.StyleFunction
}

// NewDefaultOptions returns Options for a 1024x1024 image written to os.Stdout using the default (empty) style function.
func NewDefaultOptions() *Options {

	f := svg.NewDefaultStyleFunction()

	opts := Options{
		Width:         1024,
		Height:        1024,
		Writer:        os.Stdout,
		StyleFunction: f,
	}

	return &opts
}

// FeatureToPNG renders the Who's On First feature 'f' as a PNG image and writes it to opts.Writer.
func FeatureToPNG(f []byte, opts *Options) error {

	img, err := FeatureToImage(f, opts)

	if err != nil {
		return err
	}

	err = png.Encode(opts.Writer, img)

	if err != nil {
		return err
	}

	return nil
}

// FeatureToImage renders the Who's On First feature 'f' as an image by writing it to a temporary SVG file and rasterizing
// that file. The image dimensions come from the SVG view box, which is scaled to the feature's aspect ratio.
func FeatureToImage(f []byte, opts *Options) (image.Image, error) {

	tmpfile, err := os.CreateTemp("", "svg")

	if err != nil {
		return nil, err
	}

	defer func() {

		_, err := os.Stat(tmpfile.Name())

		if !os.IsNotExist(err) {
			os.Remove(tmpfile.Name())
		}
	}()

	// log.Println("TMP", tmpfile.Name())

	svg_opts := svg.NewDefaultOptions()
	svg_opts.Writer = tmpfile
	svg_opts.Height = float64(opts.Height)
	svg_opts.Width = float64(opts.Width)
	svg_opts.StyleFunction = opts.StyleFunction

	err = svg.FeatureToSVG(f, svg_opts)

	if err != nil {
		tmpfile.Close()
		return nil, err
	}

	err = tmpfile.Close()

	if err != nil {
		return nil, err
	}

	icon, err := oksvg.ReadIcon(tmpfile.Name(), oksvg.StrictErrorMode)

	if err != nil {
		return nil, err
	}

	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)

	if w <= 0 || h <= 0 || w > maxImageDimension || h > maxImageDimension {
		return nil, fmt.Errorf("Invalid image dimensions: %dx%d", w, h)
	}

	img := image.NewRGBA(image.Rect(0, 0, w, h))

	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	raster := rasterx.NewDasher(w, h, scanner)

	icon.Draw(raster, 1.0)

	return img, nil
}

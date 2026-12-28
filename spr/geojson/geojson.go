package geojson

import ()

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	_ "github.com/whosonfirst/go-writer-featurecollection/v3"

	orb_geojson "github.com/paulmach/orb/geojson"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
	"github.com/whosonfirst/go-writer/v3"
)

// AsFeatureCollectionOptions defines options for writing results as a GeoJSON FeatureCollection.
// Reader is used to read each record, Writer receives the FeatureCollection and the path resolvers
// determine which record paths to read.
type AsFeatureCollectionOptions struct {
	// Reader is used to read each record.
	Reader reader.Reader
	// Writer is where the FeatureCollection is written.
	Writer io.Writer
	// SPRPathResolver derives the path to read for a result. If nil, the result's Path method is used.
	SPRPathResolver SPRPathResolver
	// JSONPathResolver derives the paths to read from a JSON document. It is required by AsFeatureCollectionWithJSON.
	JSONPathResolver JSONPathResolver
}

// ToFeatureCollectionOptions defines options for deriving an in-memory GeoJSON FeatureCollection.
type ToFeatureCollectionOptions struct {
	// SPRPathResolver derives the path to read for a result. If nil, the result's Path method is used.
	SPRPathResolver SPRPathResolver
	// JSONPathResolver derives the paths to read from a JSON document. It is required by ToFeatureCollectionWithJSON.
	JSONPathResolver JSONPathResolver
	// Reader is used to read each record.
	Reader reader.Reader
}

// ToFeatureCollection reads the records for each result in 'rsp' (see AsFeatureCollection) and returns them as an in-memory FeatureCollection.
func ToFeatureCollection(ctx context.Context, rsp spr.StandardPlacesResults, opts *ToFeatureCollectionOptions) (*orb_geojson.FeatureCollection, error) {

	var buf bytes.Buffer
	wr := bufio.NewWriter(&buf)

	as_opts := &AsFeatureCollectionOptions{
		Reader:           opts.Reader,
		Writer:           wr,
		SPRPathResolver:  opts.SPRPathResolver,
		JSONPathResolver: opts.JSONPathResolver,
	}

	err := AsFeatureCollection(ctx, rsp, as_opts)

	if err != nil {
		return nil, err
	}

	wr.Flush()

	return orb_geojson.UnmarshalFeatureCollection(buf.Bytes())
}

// ToFeatureCollectionWithJSON reads the records at the paths derived from 'body' (see AsFeatureCollectionWithJSON) and returns them as an in-memory FeatureCollection.
func ToFeatureCollectionWithJSON(ctx context.Context, body []byte, opts *ToFeatureCollectionOptions) (*orb_geojson.FeatureCollection, error) {

	var buf bytes.Buffer
	wr := bufio.NewWriter(&buf)

	as_opts := &AsFeatureCollectionOptions{
		Reader:           opts.Reader,
		Writer:           wr,
		SPRPathResolver:  opts.SPRPathResolver,
		JSONPathResolver: opts.JSONPathResolver,
	}

	err := AsFeatureCollectionWithJSON(ctx, body, as_opts)

	if err != nil {
		return nil, err
	}

	wr.Flush()

	return orb_geojson.UnmarshalFeatureCollection(buf.Bytes())
}

// AsFeatureCollection reads the record for each result in 'rsp' using opts.Reader, at the path from opts.SPRPathResolver
// (or the result's Path if unset), and writes them as a FeatureCollection to opts.Writer. It returns an error if a path
// can not be determined or a record can not be read or written.
func AsFeatureCollection(ctx context.Context, rsp spr.StandardPlacesResults, opts *AsFeatureCollectionOptions) error {

	r := opts.Reader

	ctx, err := writer.SetIOWriterWithContext(ctx, opts.Writer)

	if err != nil {
		return err
	}

	wr, err := writer.NewWriter(ctx, "featurecollection://?writer=io://")

	if err != nil {
		return err
	}

	defer wr.Close(ctx)

	for _, pl := range rsp.Results() {

		var path string

		if opts.SPRPathResolver != nil {

			p, err := opts.SPRPathResolver(ctx, pl)

			if err != nil {
				return err
			}

			path = p

		} else {
			path = pl.Path()
		}

		if path == "" {
			return fmt.Errorf("Unable to determine path for ID '%s'", pl.Id())
		}

		fh, err := r.Read(ctx, path)

		if err != nil {
			return err
		}

		defer fh.Close()

		_, err = wr.Write(ctx, path, fh)

		if err != nil {
			return err
		}
	}

	return nil
}

// AsFeatureCollectionWithJSON reads the records at the paths returned by opts.JSONPathResolver for 'body' and writes them
// as a FeatureCollection to opts.Writer. It returns an error if the resolver is nil or fails or a record can not be read
// or written.
func AsFeatureCollectionWithJSON(ctx context.Context, body []byte, opts *AsFeatureCollectionOptions) error {

	r := opts.Reader

	if opts.JSONPathResolver == nil {
		return errors.New("Missing JSONPathResolver function")
	}

	paths, err := opts.JSONPathResolver(ctx, body)

	if err != nil {
		return err
	}

	ctx, err = writer.SetIOWriterWithContext(ctx, opts.Writer)

	if err != nil {
		return err
	}

	wr, err := writer.NewWriter(ctx, "featurecollection://?writer=io://")

	if err != nil {
		return err
	}

	defer wr.Close(ctx)

	for _, path := range paths {

		fh, err := r.Read(ctx, path)

		if err != nil {
			return err
		}

		defer fh.Close()

		_, err = wr.Write(ctx, path, fh)

		if err != nil {
			return err
		}
	}

	return nil
}

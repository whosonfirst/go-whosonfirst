package client

import (
	"context"
	"encoding/json/v2"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/paulmach/orb/geojson"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/geo"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/grpc/request"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/grpc/spatial"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/query"
	"google.golang.org/grpc"
)

// Run performs a point-in-polygon query against a gRPC spatial server using the default flag set, parsed from the command line.
func Run(ctx context.Context) error {

	fs, err := DefaultFlagSet()

	if err != nil {
		return fmt.Errorf("Failed to create default flagset, %w", err)
	}

	return RunWithFlagSet(ctx, fs)
}

// RunWithFlagSet derives a RunOptions from fs and calls RunWithOptions.
func RunWithFlagSet(ctx context.Context, fs *flag.FlagSet) error {

	opts, err := RunOptionsFromFlagSet(ctx, fs)

	if err != nil {
		return fmt.Errorf("Failed to derive options from flagset, %w", err)
	}

	return RunWithOptions(ctx, opts)
}

// RunWithOptions sends a point-in-polygon request for opts.Latitude and opts.Longitude to the gRPC server
// at opts.Host and opts.Port, over an insecure connection, and writes the JSON-encoded response to STDOUT and/or io.Discard
// depending on opts.Stdout and opts.Null.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	pt, err := geo.NewCoordinate(opts.Longitude, opts.Latitude)

	if err != nil {
		return err
	}

	geom := geojson.NewGeometry(*pt)

	pip_q := &query.SpatialQuery{
		Geometry:            geom,
		Placetypes:          opts.Placetypes,
		Geometries:          opts.Geometries,
		AlternateGeometries: opts.AlternateGeometries,
		IsCurrent:           opts.IsCurrent,
		IsCeased:            opts.IsCeased,
		IsDeprecated:        opts.IsDeprecated,
		IsSuperseded:        opts.IsSuperseded,
		IsSuperseding:       opts.IsSuperseding,
		InceptionDate:       opts.InceptionDate,
		CessationDate:       opts.CessationDate,
		Properties:          opts.Properties,
		Sort:                opts.Sort,
	}

	spatial_req, err := request.NewPointInPolygonRequest(pip_q)

	if err != nil {
		return fmt.Errorf("Failed to create spatial PIP request, %w", err)
	}

	var grpc_opts []grpc.DialOption
	grpc_opts = append(grpc_opts, grpc.WithInsecure())

	addr := fmt.Sprintf("%s:%d", opts.Host, opts.Port)

	conn, err := grpc.Dial(addr, grpc_opts...)

	if err != nil {
		return fmt.Errorf("Failed to dial '%s', %v", addr, err)
	}

	defer conn.Close()

	client := spatial.NewSpatialClient(conn)

	stream, err := client.PointInPolygon(ctx, spatial_req)

	if err != nil {
		return fmt.Errorf("Failed to perform point in polygon operation, %w", err)
	}

	writers := make([]io.Writer, 0)

	if opts.Stdout {
		writers = append(writers, os.Stdout)
	}

	if opts.Null {
		writers = append(writers, io.Discard)
	}

	wr := io.MultiWriter(writers...)

	err = json.MarshalWrite(wr, stream)

	if err != nil {
		return fmt.Errorf("Failed to encode stream, %v", err)
	}

	return nil
}

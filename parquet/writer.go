package parquet

import (
	"context"
	"io"

	sfom_parquet "github.com/sfomuseum/go-parquet"
)

// NewWriter returns a new Parquet writer for Records, writing to 'uri'.
func NewWriter(ctx context.Context, uri string) (*sfom_parquet.ParquetWriter[*Record], error) {
	return sfom_parquet.NewWriter[*Record](ctx, uri)
}

// WriteFromReader converts the GeoJSON feature in 'r' to a Record and writes it with 'pw', returning the
// result of the write. It returns 0 and an error if the feature can't be converted.
func WriteFromReader(pw *sfom_parquet.ParquetWriter[*Record], r io.Reader) (int, error) {

	record, err := RecordFromGeoJSONReader(r)

	if err != nil {
		return 0, err
	}

	return pw.Write([]*Record{record})
}

package parquet

import (
	sfom_parquet "github.com/sfomuseum/go-parquet"
)

// FindRecord returns the Record with the Who's On First ID 'id' in the Parquet data at 'uri', or an error
// if it can't be found or read.
func FindRecord(uri string, id int64) (*Record, error) {
	return sfom_parquet.FindRecordById[*Record, int64](uri, id)
}

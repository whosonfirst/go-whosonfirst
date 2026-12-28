package dist

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"

	pq "github.com/parquet-go/parquet-go"
	"github.com/whosonfirst/go-whosonfirst/v5/distribution"
	"github.com/whosonfirst/go-whosonfirst/v5/parquet"
	"gocloud.dev/blob"
)

// listFromBucket returns 'list' along with an entry for every other Parquet file of parquet.Record rows at the
// top level of 'b', which is where new files are created, sorted by name. Parquet files with other columns are
// skipped. A file that can't be read is an error, rather than being left out of the indices.
func listFromBucket(ctx context.Context, b *blob.Bucket, list distribution.InfoList) (distribution.InfoList, error) {

	all := slices.Clone(list)
	seen := make(map[string]bool, len(list))

	for _, info := range list {
		seen[info.Name] = true
	}

	iter := b.List(&blob.ListOptions{Delimiter: "/"})

	for {

		obj, err := iter.Next(ctx)

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("Failed to list bucket, %w", err)
		}

		if obj.IsDir || !strings.HasSuffix(obj.Key, ".parquet") || seen[obj.Key] {
			continue
		}

		info, err := infoFromObject(ctx, b, obj)

		if err != nil {
			return nil, fmt.Errorf("Failed to describe %s, %w", obj.Key, err)
		}

		if info == nil {
			slog.Warn("Leaving file out of indices, it does not contain Who's On First records", "name", obj.Key)
			continue
		}

		all = append(all, info)
	}

	slices.SortFunc(all, func(a, b *distribution.Info) int {
		return strings.Compare(a.Name, b.Name)
	})

	return all, nil
}

// infoFromObject describes the Parquet file 'obj' in 'b', reading only its metadata. It returns nil if the
// file does not have the columns of parquet.Record.
func infoFromObject(ctx context.Context, b *blob.Bucket, obj *blob.ListObject) (*distribution.Info, error) {

	r := &blobReaderAt{ctx: ctx, bucket: b, key: obj.Key}

	f, err := pq.OpenFile(r, obj.Size, pq.SkipPageIndex(true), pq.SkipBloomFilters(true))

	if err != nil {
		return nil, fmt.Errorf("Failed to open Parquet file, %w", err)
	}

	for _, col := range pq.SchemaOf(parquet.Record{}).Columns() {

		// Older files don't have this column
		if slices.Equal(col, []string{"uri"}) {
			continue
		}

		_, ok := f.Schema().Lookup(col...)

		if !ok {
			return nil, nil
		}
	}

	info := &distribution.Info{
		Name:    obj.Key,
		Size:    obj.Size,
		Created: obj.ModTime.Unix(),
		Records: f.NumRows(),
	}

	return info, nil
}

// blobReaderAt implements io.ReaderAt for a file in a bucket.
type blobReaderAt struct {
	ctx    context.Context
	bucket *blob.Bucket
	key    string
}

func (r *blobReaderAt) ReadAt(p []byte, off int64) (int, error) {

	rd, err := r.bucket.NewRangeReader(r.ctx, r.key, off, int64(len(p)), nil)

	if err != nil {
		return 0, err
	}

	defer rd.Close()

	n, err := io.ReadFull(rd, p)

	if errors.Is(err, io.ErrUnexpectedEOF) {
		err = io.EOF
	}

	return n, err
}

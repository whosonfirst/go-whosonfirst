package producer

import (
	"context"
	"fmt"
	"net/url"

	"github.com/sfomuseum/go-parquet"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	wof_parquet "github.com/whosonfirst/go-whosonfirst/v5/parquet"
)

// ParquetRecord is a row in the Parquet finding aid, mapping a Who's On First ID to its repository name.
type ParquetRecord struct {
	// Id is the Who's On First ID of the record.
	Id int64 `parquet:"id"`
	// Repo is the name of the repository containing the record.
	Repo string `parquet:"repo"`
}

// ParquetProducer is a Producer that writes ParquetRecord rows to a Parquet file.
type ParquetProducer struct {
	// Producer is the embedded interface; it is left nil and its methods are implemented by ParquetProducer.
	Producer
	// writer writes rows to the Parquet file.
	writer *parquet.ParquetWriter[*ParquetRecord]
}

func init() {
	MustRegisterProducer(context.Background(), "parquet", NewParquetProducer)
}

// NewParquetProducer returns a new ParquetProducer that writes to the path of 'uri'.
// It returns an error if 'uri' can't be parsed or the Parquet writer can't be created.
func NewParquetProducer(ctx context.Context, uri string) (Producer, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	wr, err := wof_parquet.NewGenericWriter[*ParquetRecord](ctx, u.Path)

	if err != nil {
		return nil, fmt.Errorf("Failed to create parquet writer, %w", err)
	}

	p := &ParquetProducer{
		writer: wr,
	}

	return p, nil
}

// PopulateWithIterator iterates 'iterator_sources' with the iterator for 'iterator_uri', skipping alternate geometry files,
// and writes a row with each record's ID and wof:repo to the Parquet file.
func (p *ParquetProducer) PopulateWithIterator(ctx context.Context, iterator_uri string, iterator_sources ...string) error {

	iter, err := iterate.NewIterator(ctx, iterator_uri)

	if err != nil {
		return fmt.Errorf("Failed to create iterator '%s', %w", iterator_uri, err)
	}

	for rec, err := range iter.Iterate(ctx, iterator_sources...) {

		if err != nil {
			return err
		}

		body, err := rec.ReadAllAndClose()

		if err != nil {
			return fmt.Errorf("Failed to read %s, %w", rec.Path, err)
		}

		if alt.IsAlt(body) {
			continue
		}

		id, err := properties.Id(body)

		if err != nil {
			return fmt.Errorf("Failed to derive ID, %w", err)
		}

		repo, err := properties.Repo(body)

		if err != nil {
			return fmt.Errorf("Failed to derive repo, %w", err)
		}

		fa_rec := &ParquetRecord{
			Id:   id,
			Repo: repo,
		}

		p.writer.WriteRow(fa_rec)
	}

	return nil
}

// Close closes the underlying Parquet writer.
func (p *ParquetProducer) Close(ctx context.Context) error {
	return p.writer.Close()
}

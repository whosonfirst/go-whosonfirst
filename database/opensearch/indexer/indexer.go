package indexer

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/opensearch-project/opensearch-go/v4/opensearchapi"
	"github.com/opensearch-project/opensearch-go/v4/opensearchutil"
)

// Indexer indexes documents in a single OpenSearch index, either one at a time or using a bulk indexer.
type Indexer struct {
	// client is the OpenSearch API client used to index documents.
	client *opensearchapi.Client
	// index is the name of the OpenSearch index that documents are written to.
	index string
	// bulk_indexer is the bulk indexer used to queue documents. It is nil for a non-bulk Indexer.
	bulk_indexer opensearchutil.BulkIndexer
	// bulk_indexer_verbose records BulkIndexerOptions.Verbose. It is not otherwise used.
	bulk_indexer_verbose bool
}

// BulkIndexerOptions configures the number of workers and flush interval of a bulk Indexer.
type BulkIndexerOptions struct {
	// Workers is the number of bulk indexer workers. Zero means the number of CPUs.
	Workers int
	// FlushInterval is how often queued documents are flushed. Zero means the opensearchutil default.
	FlushInterval time.Duration
	// Verbose has no effect.
	//
	// Deprecated: Verbose will be removed in a future release.
	Verbose bool
}

// NewIndexer returns an Indexer that indexes each document immediately (with a refresh) rather than in bulk.
func NewIndexer(ctx context.Context, opensearch_client *opensearchapi.Client, opensearch_index string) (*Indexer, error) {

	idx := &Indexer{
		client: opensearch_client,
		index:  opensearch_index,
	}

	return idx, nil
}

// NewBulkIndexer returns an Indexer that uses a bulk indexer with 10 workers and a 30 second flush interval.
func NewBulkIndexer(ctx context.Context, opensearch_client *opensearchapi.Client, opensearch_index string) (*Indexer, error) {

	opts := &BulkIndexerOptions{
		Workers:       10,
		FlushInterval: 30 * time.Second,
	}

	return NewBulkIndexerWithOptions(ctx, opensearch_client, opensearch_index, opts)
}

// NewBulkIndexerWithOptions returns an Indexer that uses a bulk indexer configured by opts.
func NewBulkIndexerWithOptions(ctx context.Context, opensearch_client *opensearchapi.Client, opensearch_index string, opts *BulkIndexerOptions) (*Indexer, error) {

	idx, err := NewIndexer(ctx, opensearch_client, opensearch_index)

	if err != nil {
		return nil, err
	}

	bi_cfg := opensearchutil.BulkIndexerConfig{
		Index:         opensearch_index,
		Client:        opensearch_client,
		NumWorkers:    opts.Workers,
		FlushInterval: opts.FlushInterval,
		OnError: func(_ context.Context, err error) {
			if err != nil {
				slog.Error("Bulk indexer reported an error", "error", err)
			}
		},
		// OnFlushStart func(context.Context) context.Context // Called when the flush starts.
		OnFlushEnd: func(context.Context) {
			slog.Debug("Bulk indexer flush complete")
		},
	}

	bulk_idx, err := opensearchutil.NewBulkIndexer(bi_cfg)

	if err != nil {
		return nil, err
	}

	idx.bulk_indexer = bulk_idx
	idx.bulk_indexer_verbose = opts.Verbose
	return idx, nil
}

// IndexDocument JSON-encodes doc and indexes it using doc_id as the document ID.
func (idx *Indexer) IndexDocument(ctx context.Context, doc_id string, doc any) error {

	b, err := json.Marshal(doc, json.Deterministic(true))

	if err != nil {
		return err
	}

	r := bytes.NewReader(b)

	return idx.IndexDocumentWithReader(ctx, doc_id, r)
}

// IndexDocumentWithReader indexes the JSON document read from r using doc_id as the document ID. It is queued if the Indexer
// is a bulk indexer, otherwise it is indexed synchronously. It returns nil without indexing if ctx is already done.
func (idx *Indexer) IndexDocumentWithReader(ctx context.Context, doc_id string, r io.ReadSeeker) error {

	select {
	case <-ctx.Done():
		return nil
	default:
		// pass
	}

	if idx.bulk_indexer == nil {

		req := opensearchapi.IndexReq{
			Index:      idx.index,
			DocumentID: doc_id,
			Body:       r,
			Params: opensearchapi.IndexParams{
				Refresh: "true",
			},
		}

		_, err := idx.client.Index(ctx, req)

		if err != nil {
			return err
		}

		return nil
	}

	bulk_item := opensearchutil.BulkIndexerItem{
		Action:     "index",
		DocumentID: doc_id,
		Body:       r,
		OnSuccess: func(ctx context.Context, item opensearchutil.BulkIndexerItem, res opensearchapi.BulkRespItem) {
			slog.Debug("Index complete", "doc_id", doc_id)
		},

		OnFailure: func(ctx context.Context, item opensearchutil.BulkIndexerItem, res opensearchapi.BulkRespItem, err error) {
			if err != nil {
				slog.Error("Failed to index record", "doc_id", doc_id, "error", err)
			} else {
				slog.Error("Failed to index record", "doc_id", doc_id, "type", res.Error.Type, "reason", res.Error.Reason)
			}
		},
	}

	return idx.bulk_indexer.Add(ctx, bulk_item)
}

// Close flushes and closes the underlying bulk indexer, if any. It returns an error if any queued document failed
// to be indexed. It is a no-op for a non-bulk Indexer.
func (idx *Indexer) Close(ctx context.Context) error {

	if idx.bulk_indexer == nil {
		return nil
	}

	err := idx.bulk_indexer.Close(ctx)

	if err != nil {
		return err
	}

	failed := idx.bulk_indexer.Stats().NumFailed

	if failed > 0 {
		return fmt.Errorf("Failed to index %d document(s)", failed)
	}

	return nil
}

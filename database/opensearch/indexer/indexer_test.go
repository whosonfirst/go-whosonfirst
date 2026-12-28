package indexer

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/opensearch-project/opensearch-go/v4"
	"github.com/opensearch-project/opensearch-go/v4/opensearchapi"
)

func TestBulkIndexerRejectedDocument(t *testing.T) {

	server := httptest.NewServer(http.HandlerFunc(func(rsp http.ResponseWriter, req *http.Request) {
		rsp.Header().Set("Content-Type", "application/json")
		rsp.Write([]byte(`{"errors":true,"items":[{"index":{"_id":"1","status":400,"error":{"type":"mapper_parsing_exception","reason":"nope"}}}]}`))
	}))

	defer server.Close()

	client, err := opensearchapi.NewClient(opensearchapi.Config{
		Client: opensearch.Config{Addresses: []string{server.URL}},
	})

	if err != nil {
		t.Fatal(err)
	}

	idx, err := NewBulkIndexer(t.Context(), client, "test")

	if err != nil {
		t.Fatal(err)
	}

	err = idx.IndexDocumentWithReader(t.Context(), "1", strings.NewReader(`{}`))

	if err != nil {
		t.Fatal(err)
	}

	if err := idx.Close(t.Context()); err == nil {
		t.Fatal("Expected Close to report the rejected document")
	}
}

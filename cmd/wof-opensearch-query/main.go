package main

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/opensearch-project/opensearch-go/v4/opensearchapi"
	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/database/opensearch/client"
)

func main() {

	var os_index string
	var os_query_all bool
	var os_query_id string

	fs := flagset.NewFlagSet("opensearch")

	fs.StringVar(&os_index, "opensearch-index", "", "The name of the index to query.")
	fs.BoolVar(&os_query_all, "opensearch-query-all", false, "Convenience flag to auto-generate a match_all query.")
	fs.StringVar(&os_query_id, "opensearch-query-id", "", "Convenience flag to auto-generate a ids/values ID query.")

	client.AppendClientFlags(fs)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Submits a search query to OpenSearch and prints the response.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	flagset.Parse(fs)

	ctx := context.Background()

	os_client, err := client.NewClientFromFlagSet(ctx, fs)

	if err != nil {
		log.Fatalf("Failed to create opensearch client, %v", err)
	}

	q := strings.Join(fs.Args(), " ")

	if os_query_all {
		q = `{"query": { "match_all": {} }}`
	}

	if os_query_id != "" {
		q = fmt.Sprintf(`{ "query": { "ids": { "values": [ %s ] } } }`, os_query_id)
	}

	req := &opensearchapi.SearchReq{
		Indices: []string{
			os_index,
		},
		Body: strings.NewReader(q),
		Params: opensearchapi.SearchParams{
			Pretty: true,
		},
	}

	rsp, err := os_client.Search(ctx, req)

	if err != nil {
		log.Fatalf("Failed to perform query, %v", err)
	}

	err = json.MarshalWrite(os.Stdout, rsp, json.Deterministic(true))
	os.Stdout.WriteString("\n")

	if err != nil {
		log.Fatalf("Failed to copy response, %v", err)
	}

	os.Exit(0)
}

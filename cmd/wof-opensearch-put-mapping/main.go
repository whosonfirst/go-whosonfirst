package main

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"log"
	"os"

	"github.com/opensearch-project/opensearch-go/v4/opensearchapi"
	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/database/opensearch/client"
)

func main() {

	var os_index string
	var mapping string

	fs := flagset.NewFlagSet("opensearch")

	fs.StringVar(&os_index, "opensearch-index", "", "...")
	fs.StringVar(&mapping, "mapping", "", "...")

	client.AppendClientFlags(fs)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Updates the field mapping for an OpenSearch index.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	flagset.Parse(fs)

	ctx := context.Background()

	os_client, err := client.NewClientFromFlagSet(ctx, fs)

	if err != nil {
		log.Fatalf("Failed to create Opensearch client, %v", err)
	}

	r, err := os.Open(mapping)

	if err != nil {
		log.Fatalf("Failed to open mappings, %v", err)
	}

	defer r.Close()

	req := opensearchapi.MappingPutReq{
		Indices: []string{
			os_index,
		},
		Body: r,
		Params: opensearchapi.MappingPutParams{
			Pretty: true,
		},
	}

	rsp, err := os_client.Indices.Mapping.Put(ctx, req)

	if err != nil {
		log.Fatalf("Failed to put mapping for '%s', %v", os_index, err)
	}

	err = json.MarshalWrite(os.Stdout, rsp, json.Deterministic(true))
	os.Stdout.WriteString("\n")

	if err != nil {
		log.Fatalf("Failed to copy response, %v", err)
	}

	os.Exit(0)

}

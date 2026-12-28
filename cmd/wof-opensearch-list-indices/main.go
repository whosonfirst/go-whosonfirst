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

	var raw bool

	fs := flagset.NewFlagSet("opensearch")
	fs.BoolVar(&raw, "raw", false, "Display raw response JSON.")

	client.AppendClientFlags(fs)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Lists OpenSearch indexes.\n")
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

	req := &opensearchapi.CatIndicesReq{}

	rsp, err := os_client.Cat.Indices(ctx, req)

	if err != nil {
		log.Fatalf("Failed to execute request, %v", err)
	}

	if raw {
		err = json.MarshalWrite(os.Stdout, rsp, json.Deterministic(true))
		os.Stdout.WriteString("\n")

		if err != nil {
			log.Fatalf("Failed to copy response, %v", err)
		}

		return
	}

	for _, idx := range rsp.Indices {
		fmt.Printf("%s\t%s\t%s\n", idx.Health, idx.UUID, idx.Index)
	}
}

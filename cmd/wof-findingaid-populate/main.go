package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	_ "gocloud.dev/docstore/awsdynamodb/v2"
	_ "gocloud.dev/docstore/memdocstore"
	_ "modernc.org/sqlite"

	"github.com/jtacoma/uritemplates"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/provider"
)

func main() {

	var verbose bool

	iterator_uri := flag.String("iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst-iterate/v3.Iterator URI.")

	provider_uri := flag.String("provider-uri", "", "An optional whosonfirst/go-whosonfirst-findingaid/v2/provider URI to use for deriving additional sources.")

	producer_uri := flag.String("producer-uri", "csv://?archive=archive.tar.gz", "A valid whosonfirst/go-whosonfirst-findingaid/v2/producer URI.")

	atomic := flag.Bool("atomic", false, "Produce atomic findingaids for each item in a source list. If true then -producer URI must be a valid URI template containing a '{source}' variable to expand with findingaid name.")

	flag.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging.")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Scans record sources and sends ID-to-repository mappings to a finding aid producer.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	ctx := context.Background()

	iterator_sources := flag.Args()

	var prd producer.Producer
	var uri_t *uritemplates.UriTemplate

	if *atomic {

		t, err := uritemplates.Parse(*producer_uri)

		if err != nil {
			log.Fatalf("Unable to parse -producer-uri flag as a URI template, %v", err)
		}

		str_names := strings.Join(t.Names(), "")

		if str_names != "source" {
			log.Fatalf("Unexpected URI template, must only contain a {source} variable")
		}

		p, err := producer.NewProducer(ctx, "null://")

		if err != nil {
			log.Fatalf("Failed to create null producer, %v", err)
		}

		prd = p
		uri_t = t

	} else {

		p, err := producer.NewProducer(ctx, *producer_uri)

		if err != nil {
			log.Fatalf("Failed to create new producer, %v", err)
		}

		prd = p
	}

	if *provider_uri != "" {

		prv, err := provider.NewProvider(ctx, *provider_uri)

		if err != nil {
			log.Fatalf("Failed to create new provider, %v", err)
		}

		sources, err := prv.IteratorSources(ctx)

		if err != nil {
			log.Fatalf("Failed to derive sources, %v", err)
		}

		for _, s := range sources {

			iterator_sources = append(iterator_sources, s)
		}

	}

	if *atomic {

		for _, src := range iterator_sources {

			n := filepath.Base(src)

			values := map[string]any{
				"source": n,
			}

			local_uri, err := uri_t.Expand(values)

			if err != nil {
				log.Fatalf("Failed to expand URI template for %s, %v", src, err)
			}

			prd, err := producer.NewProducer(ctx, local_uri)

			if err != nil {
				log.Fatalf("Failed to create new producer for %s, %v", local_uri, err)
			}

			err = prd.PopulateWithIterator(ctx, *iterator_uri, src)

			if err != nil {
				log.Fatalf("Failed to populate finding aid for %s, %v", src, err)
			}

			err = prd.Close(ctx)

			if err != nil {
				log.Fatalf("Failed to close producer for %s, %v", src, err)
			}
		}

	} else {

		err := prd.PopulateWithIterator(ctx, *iterator_uri, iterator_sources...)

		if err != nil {
			log.Fatalf("Failed to populate finding aid, %v", err)
		}

		// Some producers don't write anything until they are closed
		err = prd.Close(ctx)

		if err != nil {
			log.Fatalf("Failed to close producer, %v", err)
		}
	}
}

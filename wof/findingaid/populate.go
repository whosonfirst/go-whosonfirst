package findingaid

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jtacoma/uritemplates"
	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/provider"
	_ "gocloud.dev/docstore/awsdynamodb/v2"
	_ "gocloud.dev/docstore/memdocstore"
	_ "modernc.org/sqlite"
)

// runPopulate reads records from one or more sources and sends their ID-to-repository mappings to a producer.
func runPopulate(ctx context.Context, args []string) error {

	var iterator_uri string
	var provider_uri string
	var producer_uri string
	var atomic bool
	var verbose bool

	fs := flagset.NewFlagSet("findingaid populate")
	fs.StringVar(&iterator_uri, "iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst-iterate/v3.Iterator URI.")
	fs.StringVar(&provider_uri, "provider-uri", "", "An optional whosonfirst/go-whosonfirst/v5/findingaid/provider URI to use for deriving additional sources.")
	fs.StringVar(&producer_uri, "producer-uri", "csv://?archive=archive.tar.gz", "A valid whosonfirst/go-whosonfirst/v5/findingaid/producer URI.")
	fs.BoolVar(&atomic, "atomic", false, "Produce atomic findingaids for each item in a source list. If true then -producer-uri must be a valid URI template containing a '{source}' variable to expand with findingaid name.")
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Scans record sources and sends ID-to-repository mappings to a finding aid producer.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s findingaid populate [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	setVerbose(verbose)

	var prd producer.Producer
	var uri_t *uritemplates.UriTemplate

	if atomic {

		t, err := uritemplates.Parse(producer_uri)

		if err != nil {
			return fmt.Errorf("Unable to parse -producer-uri flag as a URI template, %w", err)
		}

		if strings.Join(t.Names(), "") != "source" {
			return fmt.Errorf("Unexpected URI template, must only contain a {source} variable")
		}

		uri_t = t

	} else {

		p, err := producer.NewProducer(ctx, producer_uri)

		if err != nil {
			return fmt.Errorf("Failed to create new producer, %w", err)
		}

		prd = p
	}

	sources := fs.Args()

	if provider_uri != "" {

		prv, err := provider.NewProvider(ctx, provider_uri)

		if err != nil {
			return fmt.Errorf("Failed to create new provider, %w", err)
		}

		prv_sources, err := prv.IteratorSources(ctx)

		if err != nil {
			return fmt.Errorf("Failed to derive sources, %w", err)
		}

		sources = append(sources, prv_sources...)
	}

	if !atomic {

		err := prd.PopulateWithIterator(ctx, iterator_uri, sources...)

		if err != nil {
			return fmt.Errorf("Failed to populate finding aid, %w", err)
		}

		// Some producers don't write anything until they are closed
		err = prd.Close(ctx)

		if err != nil {
			return fmt.Errorf("Failed to close producer, %w", err)
		}

		return nil
	}

	for _, src := range sources {

		values := map[string]any{
			"source": filepath.Base(src),
		}

		local_uri, err := uri_t.Expand(values)

		if err != nil {
			return fmt.Errorf("Failed to expand URI template for %s, %w", src, err)
		}

		prd, err := producer.NewProducer(ctx, local_uri)

		if err != nil {
			return fmt.Errorf("Failed to create new producer for %s, %w", local_uri, err)
		}

		err = prd.PopulateWithIterator(ctx, iterator_uri, src)

		if err != nil {
			return fmt.Errorf("Failed to populate finding aid for %s, %w", src, err)
		}

		err = prd.Close(ctx)

		if err != nil {
			return fmt.Errorf("Failed to close producer for %s, %w", src, err)
		}
	}

	return nil
}

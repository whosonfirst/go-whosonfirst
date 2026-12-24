package findingaid

import (
	"context"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/provider"
)

// runSources prints the iterator sources supplied by the -provider-uri provider.
func runSources(ctx context.Context, args []string) error {

	var provider_uri string
	var uri_template string

	fs := flagset.NewFlagSet("findingaid sources")
	fs.StringVar(&provider_uri, "provider-uri", "github://whosonfirst-data", "A valid whosonfirst/go-whosonfirst/v5/findingaid/provider URI.")
	fs.StringVar(&uri_template, "uri-template", "", "An optional URI template, with a {repo} variable, used to format each source.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Lists iterator sources supplied by a finding aid provider.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s findingaid sources [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	pr, err := provider.NewProvider(ctx, provider_uri)

	if err != nil {
		return fmt.Errorf("Failed to create new provider, %w", err)
	}

	var sources []string

	if uri_template != "" {
		sources, err = pr.IteratorSourcesWithURITemplate(ctx, uri_template)
	} else {
		sources, err = pr.IteratorSources(ctx)
	}

	if err != nil {
		return fmt.Errorf("Failed to derive sources, %w", err)
	}

	for _, s := range sources {
		fmt.Println(s)
	}

	return nil
}

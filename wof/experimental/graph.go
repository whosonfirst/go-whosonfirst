package experimental

import (
	"context"
	"fmt"

	app_graph "github.com/whosonfirst/go-whosonfirst/v5/app/graph"
)

func runGraph(ctx context.Context, args []string) error {

	opts := app_graph.DefaultRunOptions()
	fs := app_graph.FlagSetWithOptions("wof experimental graph", opts)
	usage := fs.Usage
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), warning)
		usage()
	}

	err := opts.ParseFlags(fs, args)

	if err != nil {
		return err
	}

	return app_graph.RunWithOptions(ctx, opts)
}

package experimental

import (
	"context"
	"fmt"

	"github.com/whosonfirst/go-whosonfirst/v5/app/validate/relationships"
)

func runValidateRelationships(ctx context.Context, args []string) error {

	opts := relationships.DefaultRunOptions()
	fs := relationships.FlagSetWithOptions("wof experimental validate-relationships", opts)
	usage := fs.Usage
	fs.Usage = func() {

		out := fs.Output()
		fmt.Fprintln(out, warning)
		usage()
	}

	err := opts.ParseFlags(fs, args)

	if err != nil {
		return err
	}

	return relationships.RunWithOptions(ctx, opts)
}

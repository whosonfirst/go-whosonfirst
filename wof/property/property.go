package property

import (
	"context"
	"fmt"
	_ "log/slog"
	"strings"

	"github.com/sfomuseum/go-csvdict/v2"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/uris"
	"os"
)

// PropertyCommand is the wof.Command that prints properties of records.
type PropertyCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by PropertyCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "property", NewPropertyCommand)
}

// NewPropertyCommand returns a new PropertyCommand; 'cmd' is ignored.
func NewPropertyCommand(ctx context.Context, cmd string) (wof.Command, error) {

	c := &PropertyCommand{}
	return c, nil
}

// Run handles the "rename" subcommand when args[0] is "rename". Otherwise it parses 'args' using DefaultFlagSet
// and prints the requested properties of each record named by the remaining arguments, either one value per line
// or, if the format is "csv", as CSV rows to STDOUT.
func (c *PropertyCommand) Run(ctx context.Context, args []string) error {

	if len(args) > 0 && args[0] == "rename" {
		return runRename(ctx, args[1:])
	}

	fs := DefaultFlagSet()
	fs.Parse(args)

	fs_uris := fs.Args()

	var csv_wr *csvdict.Writer

	if prefix != "" {

		prefix = strings.TrimRight(prefix, ".")

		for idx, p := range paths {
			paths[idx] = fmt.Sprintf("%s.%s", prefix, p)
		}
	}

	cb := func(ctx context.Context, cb_uri string) error {

		body, err := reader.BytesFromURI(ctx, cb_uri)

		if err != nil {
			return fmt.Errorf("Failed to open %s for reading, %w", cb_uri, err)
		}

		switch format {
		case "csv":

			out := map[string]string{
				"uri": cb_uri,
			}

			for _, path := range paths {
				rsp := gjson.GetBytes(body, path)
				out[path] = rsp.String()
			}

			if csv_wr == nil {

				wr, err := csvdict.NewWriter(os.Stdout)

				if err != nil {
					return fmt.Errorf("Failed to create new CSV writer, %w", err)
				}

				csv_wr = wr
			}

			err = csv_wr.WriteRow(out)

			if err != nil {
				return fmt.Errorf("Failed to write CSV row for %s, %w", cb_uri, err)
			}

			csv_wr.Flush()

		default:

			for _, path := range paths {
				rsp := gjson.GetBytes(body, path)
				fmt.Println(rsp.String())
			}
		}

		return nil
	}

	return uris.ExpandURIsWithCallback(ctx, cb, fs_uris...)
}

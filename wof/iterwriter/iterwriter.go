package iterwriter

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	iterwriter_app "github.com/whosonfirst/go-whosonfirst/v5/app/iterate/writer"
	iterwriter "github.com/whosonfirst/go-whosonfirst/v5/iterate/writer"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-writer/v3"
)

// repo_placeholder is the string in a -writer-uri value which is replaced by the name of each source.
const repo_placeholder = "{repo}"

// IterWriterCommand is the wof.Command that copies Who's On First records from an iterator to a writer.
type IterWriterCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "iter-writer", NewIterWriterCommand)
}

// NewIterWriterCommand returns a new IterWriterCommand; 'cmd' is ignored.
func NewIterWriterCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &IterWriterCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and writes the records from each source, which are the remaining
// arguments or (for git:// iterators) derived from the -git-* flags, to the -writer-uri writer.
func (c *IterWriterCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if writer_uri == "" {
		return fmt.Errorf("Missing -writer-uri flag")
	}

	sources, err := source_opts.Sources(fs.Args())

	if err != nil {
		return err
	}

	cb := source_opts.CallbackFunc()

	if !strings.Contains(writer_uri, repo_placeholder) {
		return copyRecords(ctx, writer_uri, sources, cb)
	}

	// Check every name up front so that one source can't overwrite the output of another
	names, err := iterwriter_app.SourceNames(sources)

	if err != nil {
		return err
	}

	for i, source := range sources {

		source_writer_uri := strings.ReplaceAll(writer_uri, repo_placeholder, names[i])

		err := copyRecords(ctx, source_writer_uri, []string{source}, cb)

		if err != nil {
			return err
		}
	}

	return nil
}

// copyRecords iterates 'sources' passing each record to 'cb' along with a writer created from 'target_uri'.
func copyRecords(ctx context.Context, target_uri string, sources []string, cb iterwriter.IterwriterCallback) error {

	wr, err := writer.NewWriter(ctx, target_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer for %s, %w", target_uri, err)
	}

	opts := &iterwriter_app.RunOptions{
		Writer:        wr,
		IteratorURI:   source_opts.IteratorURI,
		IteratorPaths: sources,
		CallbackFunc:  cb,
		Verbose:       source_opts.Verbose,
	}

	slog.Debug("Start writing records", "sources", sources, "target", target_uri)

	err = iterwriter_app.RunWithOptions(ctx, opts)

	if err != nil {
		// RunWithOptions only closes the writer on success
		wr.Close(ctx)
		return fmt.Errorf("Failed to write records to %s, %w", target_uri, err)
	}

	slog.Debug("Finished writing records", "target", target_uri)
	return nil
}

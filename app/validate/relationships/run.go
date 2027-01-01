// Package relationships runs the source-based relationship validator for CLI applications.
package relationships

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/x/validate/relationships"
)

// ErrFindings means the report was written successfully but contains errors.
var ErrFindings = errors.New("Relationship errors found")

// RunOptions separates command settings from the caller's validation policy.
type RunOptions struct {
	// Validation defines the placetype, lineage and repair rules for this collection.
	Validation relationships.Options

	// IteratorURI selects the reader for all sources. Only repo:// supports writes.
	IteratorURI string

	// Sources lists the inputs to check together, such as related repository roots.
	Sources []string

	// Format selects the findings serializer: text, csv or json.
	Format string

	// Check limits findings, exit status and corrections to one rule. An empty
	// name selects all rules. All documents still contribute evidence.
	Check string

	// Fix requests a correction plan. It does not by itself authorize writes.
	Fix bool

	// FixControlled allows otherwise eligible edits to properties protected by wof:controlled.
	FixControlled bool

	// DryRun previews the plan without writing. DefaultRunOptions enables it.
	DryRun bool

	// Output receives only the serialized findings, normally on standard output.
	Output io.Writer

	// Progress receives proposed or applied edits and the summary, normally on standard error.
	Progress io.Writer
}

// DefaultRunOptions returns a read-only configuration for local repositories.
func DefaultRunOptions() *RunOptions {

	return &RunOptions{
		IteratorURI: "repo://",
		Format:      "text",
		DryRun:      true,
		Output:      os.Stdout,
		Progress:    os.Stderr,
	}
}

// FlagSetWithOptions binds flags after the caller has selected its policy.
func FlagSetWithOptions(name string, opts *RunOptions) *flag.FlagSet {

	fs := flagset.NewFlagSet(name)
	fs.Init(name, flag.ContinueOnError)

	checks := opts.Validation.Checks()
	names := strings.Join(checks, ", ")

	fs.StringVar(&opts.IteratorURI, "iterator-uri", opts.IteratorURI, "WOF iterator URI.")
	fs.StringVar(&opts.Format, "format", opts.Format, "Output format: text, json or csv.")
	fs.StringVar(&opts.Check, "check", opts.Check, "Restrict reporting and repairs to one check: "+names)
	fs.BoolVar(&opts.Fix, "fix", opts.Fix, "Plan unambiguous hierarchy additions and mz:is_current corrections.")
	fs.BoolVar(&opts.FixControlled, "fix-controlled", opts.FixControlled, "With -fix, include eligible changes to properties listed in wof:controlled.")
	fs.BoolVar(&opts.DryRun, "dry-run", opts.DryRun, "With -fix, preview changes instead of writing local repo:// files.")

	fs.Usage = func() {

		out := fs.Output()
		fmt.Fprintf(out, "Usage: %s [options] source [source...]\n", name)
		fs.PrintDefaults()
	}

	return fs
}

// ParseFlags parses the shared flags and collects the remaining source arguments.
func (opts *RunOptions) ParseFlags(fs *flag.FlagSet, args []string) error {

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	opts.Sources = fs.Args()
	return opts.validate()
}

func (opts *RunOptions) validate() error {

	if len(opts.Sources) == 0 {
		return fmt.Errorf("Missing iterator sources")
	}

	checks := opts.Validation.Checks()

	if opts.Check != "" && !slices.Contains(checks, opts.Check) {
		return fmt.Errorf("Unknown relationship check %q", opts.Check)
	}

	switch opts.Format {
	case "text", "csv", "json":
	default:
		return fmt.Errorf("Invalid format %q", opts.Format)
	}

	if opts.Output == nil || opts.Progress == nil {
		return fmt.Errorf("Missing report or progress writer")
	}

	return nil
}

// RunWithOptions validates all sources, applies at most one plan, and reports
// remaining findings. No edits are made unless Fix is true and DryRun is false.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	err := opts.validate()

	if err != nil {
		return err
	}

	write := opts.Fix && !opts.DryRun

	if write {
		parsed_uri, parse_err := url.Parse(opts.IteratorURI)

		if parse_err != nil {
			return fmt.Errorf("Failed to parse iterator URI %q, %w", opts.IteratorURI, parse_err)
		}

		if parsed_uri.Scheme != "repo" || parsed_uri.RawQuery != "" {
			return fmt.Errorf("Writing corrections requires the unfiltered local repo:// iterator")
		}
	}

	v, err := relationships.Validate(ctx, opts.IteratorURI, opts.Sources, opts.Validation)

	if err != nil {
		return fmt.Errorf("Failed to validate records, %w", err)
	}

	if opts.Fix {
		plan := v.PlanFixes(opts.Check, opts.FixControlled)
		applied, err := runPlan(ctx, opts, plan)

		if err != nil {
			total := len(plan)
			return fmt.Errorf("Stopped after %d of %d corrections; earlier writes were not rolled back: %w", applied, total, err)
		}

		if applied > 0 {
			v, err = relationships.Validate(ctx, opts.IteratorURI, opts.Sources, opts.Validation)

			if err != nil {
				return fmt.Errorf("Failed to recheck records after %d writes, %w", applied, err)
			}
		}
	}

	findings := v.Report(opts.Check)
	err = printReport(opts.Output, findings, opts.Format)

	if err != nil {
		return fmt.Errorf("Failed to write report, %w", err)
	}

	count := v.Count()
	err = printSummary(opts.Progress, findings, count)

	if err != nil {
		return fmt.Errorf("Failed to write report summary, %w", err)
	}

	for _, f := range findings {
		if f.Severity == "error" {
			return ErrFindings
		}
	}

	return nil
}

func runPlan(ctx context.Context, opts *RunOptions, plan []relationships.Correction) (int, error) {

	tag := "DRY-RUN"
	completed := plan
	applied := 0
	var apply_err error

	if !opts.DryRun {
		applied, apply_err = relationships.Apply(ctx, plan)
		completed = plan[:applied]
		tag = "FIXED"
	}

	for _, fix := range completed {
		err := printCorrection(opts.Progress, tag, fix)

		if err != nil {
			write_err := fmt.Errorf("Failed to report correction, %w", err)
			return applied, errors.Join(apply_err, write_err)
		}
	}

	if apply_err != nil {
		return applied, apply_err
	}

	var err error

	if opts.DryRun {
		total := len(plan)
		_, err = fmt.Fprintf(opts.Progress, "Dry-run: %d record(s) would be updated.\n", total)
	} else if applied > 0 {
		_, err = fmt.Fprintf(opts.Progress, "Updated %d record(s). Rechecking all sources.\n", applied)
	}

	if err != nil {
		return applied, fmt.Errorf("Failed to report correction count, %w", err)
	}

	return applied, nil
}

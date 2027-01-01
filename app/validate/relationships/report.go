package relationships

import (
	"encoding/csv"
	"encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/x/validate/relationships"
)

// Keep the original eight CSV positions when adding provenance.
var columns = []string{
	"check", "severity", "controlled", "id", "repo",
	"placetype", "message", "repairable", "source", "path",
}

func findingValues(f relationships.Finding) []string {

	controlled := strconv.FormatBool(f.Controlled)
	id := strconv.FormatInt(f.ID, 10)
	repairable := strconv.FormatBool(f.Repairable)

	return []string{
		f.Check,
		f.Severity,
		controlled,
		id,
		f.Repo,
		f.Placetype,
		f.Message,
		repairable,
		f.Source,
		f.Path,
	}
}

func printCorrection(out io.Writer, tag string, fix relationships.Correction) error {

	id, repo, _, path := fix.Target()
	changes := fix.Changes()
	details := make([]string, 0, len(changes))

	for _, edit := range changes {
		detail := fmt.Sprintf("%s=%d", edit.Path, edit.Value)
		details = append(details, detail)
	}

	values := strings.Join(details, ", ")
	evidence := fix.Reasons()
	reasons := strings.Join(evidence, ", ")

	_, err := fmt.Fprintf(out, "[%s] repo=%s id=%d path=%s: %s (%s)\n", tag, repo, id, path, values, reasons)
	return err
}

func printReport(out io.Writer, findings []relationships.Finding, format string) error {

	switch format {
	case "json":
		return printJSON(out, findings)
	case "csv":
		return printCSV(out, findings)
	case "text":
		return printText(out, findings)
	default:
		return fmt.Errorf("Invalid format %q", format)
	}
}

func printJSON(out io.Writer, findings []relationships.Finding) error {

	err := json.MarshalWrite(out, findings)

	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(out)
	return err
}

func printCSV(out io.Writer, findings []relationships.Finding) error {

	wr := csv.NewWriter(out)
	err := wr.Write(columns)

	if err != nil {
		return err
	}

	for _, f := range findings {
		row := findingValues(f)
		err = wr.Write(row)

		if err != nil {
			return err
		}
	}

	wr.Flush()
	return wr.Error()
}

func printText(out io.Writer, findings []relationships.Finding) error {

	for _, f := range findings {
		values := findingValues(f)

		for i, value := range values {
			if value == "" || strings.ContainsAny(value, " \t\r\n\"\\=") {
				value = strconv.Quote(value)
			}

			values[i] = columns[i] + "=" + value
		}

		line := strings.Join(values, " ")
		_, err := fmt.Fprintln(out, line)

		if err != nil {
			return err
		}
	}

	return nil
}

func printSummary(out io.Writer, findings []relationships.Finding, count int) error {

	counts := make(map[string]int)
	errors_count := 0

	for _, f := range findings {
		counts[f.Check]++

		if f.Severity == "error" {
			errors_count++
		}
	}

	warnings_count := len(findings) - errors_count
	_, err := fmt.Fprintf(out, "Checked %d records: %d errors, %d warnings\n", count, errors_count, warnings_count)

	if err != nil {
		return err
	}

	check_names := maps.Keys(counts)
	names := slices.Sorted(check_names)

	for _, name := range names {
		_, err := fmt.Fprintf(out, "  %-30s %d\n", name, counts[name])

		if err != nil {
			return err
		}
	}

	return nil
}

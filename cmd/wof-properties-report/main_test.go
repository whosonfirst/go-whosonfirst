package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMainOverwritesReport(t *testing.T) {

	root := t.TempDir()
	props := filepath.Join(root, "properties")
	report := filepath.Join(root, "report.csv")

	err := os.Mkdir(props, 0755)

	if err != nil {
		t.Fatal(err)
	}

	prop := `{"id":1,"prefix":"wof","name":"id","description":"test"}`

	err = os.WriteFile(filepath.Join(props, "id.json"), []byte(prop), 0644)

	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(report, []byte(strings.Repeat("stale\n", 1000)), 0644)

	if err != nil {
		t.Fatal(err)
	}

	args := os.Args
	defer func() { os.Args = args }()

	os.Args = []string{"test", "-properties", props, "-report", report}

	main()

	body, err := os.ReadFile(report)

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(body), "stale") || !strings.Contains(string(body), "wof") {
		t.Fatalf("Unexpected report: %q", body)
	}
}

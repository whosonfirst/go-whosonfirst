package main

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMainFlushesOutput(t *testing.T) {

	root := t.TempDir()
	archive := filepath.Join(root, "test.tar.gz")

	f, err := os.Create(archive)

	if err != nil {
		t.Fatal(err)
	}

	gw := gzip.NewWriter(f)
	tw := tar.NewWriter(gw)

	files := map[string]string{
		sources_csv: "id,name\n1,test-repo\n",
		catalog_csv: "id,repo_id\n101,1\n",
	}

	for name, body := range files {

		err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(body))})

		if err != nil {
			t.Fatal(err)
		}

		_, err = tw.Write([]byte(body))

		if err != nil {
			t.Fatal(err)
		}
	}

	for _, c := range []func() error{tw.Close, gw.Close, f.Close} {

		err := c()

		if err != nil {
			t.Fatal(err)
		}
	}

	out, err := os.Create(filepath.Join(root, "out.csv"))

	if err != nil {
		t.Fatal(err)
	}

	stdout, args := os.Stdout, os.Args
	defer func() { os.Stdout, os.Args = stdout, args }()

	os.Stdout = out
	os.Args = []string{"test", archive}

	main()

	body, err := os.ReadFile(out.Name())

	if err != nil {
		t.Fatal(err)
	}

	for _, v := range []string{"101", "test-repo"} {

		if !strings.Contains(string(body), v) {
			t.Fatalf("Output is missing %s: %q", v, body)
		}
	}
}

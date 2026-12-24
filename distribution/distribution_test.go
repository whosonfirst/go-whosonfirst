package distribution

import (
	"context"
	"strings"
	"testing"

	"gocloud.dev/blob/memblob"
)

func TestNullDistribution(t *testing.T) {

	ctx := context.Background()

	b := memblob.OpenBucket(nil)
	defer b.Close()

	d, err := NewDistribution(ctx, "null://", b)

	if err != nil {
		t.Fatalf("Failed to create distribution, %v", err)
	}

	defer d.Abort()

	wr, err := d.NewSourceWriter(ctx, "source")

	if err != nil {
		t.Fatalf("Failed to create source writer, %v", err)
	}

	if _, err := wr.Write(ctx, "1.geojson", strings.NewReader("{}")); err != nil {
		t.Fatalf("Failed to write, %v", err)
	}

	if err := wr.Close(ctx); err != nil {
		t.Fatalf("Failed to close source writer, %v", err)
	}

	list, err := d.Commit(ctx)

	if err != nil || len(list) != 0 {
		t.Fatalf("Unexpected Commit result: %v, %v", list, err)
	}

	if err := d.Close(); err != nil {
		t.Fatalf("Failed to close distribution, %v", err)
	}
}

func TestInfoListAsJSONEmpty(t *testing.T) {

	var b strings.Builder

	if err := InfoList(nil).AsJSON(&b); err != nil {
		t.Fatalf("Failed to write JSON, %v", err)
	}

	if b.String() != "[]" {
		t.Fatalf("Unexpected JSON: %s", b.String())
	}
}

func TestInfoListAsHTML(t *testing.T) {

	i := &Info{
		Name:    "<a&b>.parquet",
		Size:    1500000,
		Created: 1700000000,
		Records: 1234567,
	}

	record := struct {
		Id      int64  `parquet:"id" description:"An <id>."`
		Geom    []byte `parquet:"geometry,geometry,zstd"`
		Props   []byte `parquet:"properties,json,zstd"`
		Skipped string `parquet:"-"`
		private string
	}{}

	expected := `<h2>Record format</h2>
<table border="1">
<thead>
<tr><th>Column</th><th>Type</th><th>Description</th></tr>
</thead>
<tbody>
<tr><td>id</td><td>int64</td><td>An &lt;id&gt;.</td></tr>
<tr><td>geometry</td><td>geometry</td><td></td></tr>
<tr><td>properties</td><td>JSON</td><td></td></tr>
</tbody>
</table>
<h2>Files</h2>
<p>This information is available as machine-readable data at: <a href="index.json">index.json</a></p>
<ul>
<li>Name: <a href="%3Ca&amp;b%3E.parquet">&lt;a&amp;b&gt;.parquet</a></li>
<li>Size: 1.5 MB</li>
<li>Created: November 14, 2023 22:13:20 UTC</li>
<li>Records: 1,234,567</li>
</ul>
</body>`

	var b strings.Builder

	if err := (InfoList{i}).AsHTML(&b, record); err != nil {
		t.Fatalf("Failed to write HTML, %v", err)
	}

	if !strings.Contains(b.String(), expected) {
		t.Fatalf("Unexpected HTML:\n%s", b.String())
	}
}

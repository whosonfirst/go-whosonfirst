package wasm_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/whosonfirst/go-whosonfirst/v5/format"
	"github.com/whosonfirst/go-whosonfirst/v5/validate"
	"github.com/whosonfirst/go-whosonfirst/v5/wasm/export"
	"github.com/whosonfirst/go-whosonfirst/v5/wasm/placetypes"
)

const testFeature = `{
	"type": "Feature",
	"properties": {
		"wof:id": 101736545,
		"wof:name": "Montréal",
		"wof:placetype": "locality",
		"wof:parent_id": -1,
		"wof:country": "CA",
		"wof:repo": "whosonfirst-data-admin-ca",
		"wof:belongsto": [],
		"wof:hierarchy": [],
		"src:geom": "quattroshapes",
		"edtf:inception": "",
		"edtf:cessation": "",
		"geom:area": 0.25
	},
	"geometry": {"type": "Polygon", "coordinates": [[[-73.9, 45.4], [-73.4, 45.4], [-73.4, 45.7], [-73.9, 45.4]]]}
}`

// wasiModule is a WASI reactor module loaded in the same way as a host outside of Go would load it.
type wasiModule struct {
	ctx    context.Context
	module api.Module
}

// TestWASIModules builds each of the WASI commands, loads the resulting module and calls its functions, comparing the
// results with those of the equivalent Go code. The TinyGo builds are only tested if TinyGo is installed.
func TestWASIModules(t *testing.T) {

	if testing.Short() {
		t.Skip("Skipping WASI module builds in short mode")
	}

	tests := []struct {
		command string
		tinygo  bool
		checks  []func(*testing.T, *wasiModule)
	}{
		{command: "wof-wasi", checks: []func(*testing.T, *wasiModule){checkFormat, checkExport, checkValidate, checkPlacetypes}},
		{command: "wof-format-wasi", checks: []func(*testing.T, *wasiModule){checkFormat}},
		{command: "wof-export-wasi", checks: []func(*testing.T, *wasiModule){checkExport}},
		{command: "wof-validate-wasi", checks: []func(*testing.T, *wasiModule){checkValidate}},
		{command: "wof-placetypes-wasi", checks: []func(*testing.T, *wasiModule){checkPlacetypes}},
		// TinyGo can not build working format or export modules. See README.md.
		{command: "wof-validate-wasi", tinygo: true, checks: []func(*testing.T, *wasiModule){checkValidate}},
		{command: "wof-placetypes-wasi", tinygo: true, checks: []func(*testing.T, *wasiModule){checkPlacetypes}},
	}

	for _, test := range tests {

		name := test.command

		if test.tinygo {
			name = name + "-tinygo"
		}

		t.Run(name, func(t *testing.T) {

			m := loadModule(t, test.command, test.tinygo)

			checkABI(t, m)

			for _, check := range test.checks {
				check(t, m)
			}
		})
	}
}

// loadModule compiles the command named 'command' and instantiates the resulting module.
func loadModule(t *testing.T, command string, tinygo bool) *wasiModule {

	t.Helper()

	ctx := t.Context()
	path := filepath.Join(t.TempDir(), command+".wasm")
	source := "../cmd/" + command

	var cmd *exec.Cmd

	if tinygo {

		_, err := exec.LookPath("tinygo")

		if err != nil {
			t.Skip("TinyGo is not installed")
		}

		cmd = exec.CommandContext(ctx, "tinygo", "build", "-target", "wasip1", "-buildmode=c-shared", "-no-debug", "-o", path, source)

	} else {

		cmd = exec.CommandContext(ctx, "go", "build", "-buildmode=c-shared", "-o", path, source)
		cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
	}

	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Fatalf("Failed to build %s, %v\n%s", command, err, output)
	}

	body, err := os.ReadFile(path)

	if err != nil {
		t.Fatalf("Failed to read %s, %v", path, err)
	}

	r := wazero.NewRuntime(ctx)

	t.Cleanup(func() {
		r.Close(context.Background())
	})

	_, err = wasi_snapshot_preview1.Instantiate(ctx, r)

	if err != nil {
		t.Fatalf("Failed to instantiate WASI, %v", err)
	}

	stderr := new(bytes.Buffer)

	config := wazero.NewModuleConfig().
		WithStartFunctions("_initialize").
		WithSysWalltime().
		WithSysNanotime().
		WithRandSource(rand.Reader).
		WithStderr(stderr)

	module, err := r.InstantiateWithConfig(ctx, body, config)

	if err != nil {
		t.Fatalf("Failed to load %s, %v\n%s", command, err, stderr)
	}

	return &wasiModule{ctx: ctx, module: module}
}

// invoke calls the exported function 'name' and returns its single result, or zero if it has none.
func (m *wasiModule) invoke(t *testing.T, name string, args ...uint64) uint64 {

	t.Helper()

	fn := m.module.ExportedFunction(name)

	if fn == nil {
		t.Fatalf("Module does not export %s", name)
	}

	results, err := fn.Call(m.ctx, args...)

	if err != nil {
		t.Fatalf("Failed to call %s, %v", name, err)
	}

	if len(results) == 0 {
		return 0
	}

	return results[0]
}

// call passes each of 'inputs' to the function named 'name', following the steps a host is expected to take, and returns
// the status and body of the result.
func (m *wasiModule) call(t *testing.T, name string, inputs ...string) (byte, []byte) {

	t.Helper()

	args := make([]uint64, 0)

	for _, input := range inputs {

		ptr := m.invoke(t, "wof_alloc", uint64(len(input)))

		if !m.module.Memory().WriteString(uint32(ptr), input) {
			t.Fatalf("Failed to write input for %s", name)
		}

		defer m.invoke(t, "wof_free", ptr)
		args = append(args, ptr, uint64(len(input)))
	}

	return m.result(t, m.invoke(t, name, args...))
}

// result reads and then releases the result buffer described by 'packed'.
func (m *wasiModule) result(t *testing.T, packed uint64) (byte, []byte) {

	t.Helper()

	ptr := uint32(packed >> 32)
	length := uint32(packed)

	view, ok := m.module.Memory().Read(ptr, length)

	if !ok || length == 0 {
		t.Fatalf("Invalid result buffer, address %d length %d", ptr, length)
	}

	// The view is only valid until the next call to the module
	body := bytes.Clone(view)
	m.invoke(t, "wof_free", uint64(ptr))

	return body[0], body[1:]
}

// expectOutput calls 'name' and fails unless it succeeds with 'expected' as its output.
func (m *wasiModule) expectOutput(t *testing.T, expected []byte, name string, inputs ...string) {

	t.Helper()

	status, body := m.call(t, name, inputs...)

	if status != 0 {
		t.Errorf("%s %q failed, %s", name, inputs, body)
		return
	}

	if !bytes.Equal(body, expected) {
		t.Errorf("Unexpected output from %s %q\ngot:  %s\nwant: %s", name, inputs, body, expected)
	}
}

// expectError calls 'name' and fails unless it returns an error containing 'message'.
func (m *wasiModule) expectError(t *testing.T, message string, name string, inputs ...string) {

	t.Helper()

	status, body := m.call(t, name, inputs...)

	if status != 1 || !strings.Contains(string(body), message) {
		t.Errorf("Expected %s %q to fail with '%s', got status %d and '%s'", name, inputs, message, status, body)
	}
}

func checkABI(t *testing.T, m *wasiModule) {

	version := m.invoke(t, "wof_abi_version")

	if version != 1 {
		t.Fatalf("Unexpected ABI version %d", version)
	}
}

func checkFormat(t *testing.T, m *wasiModule) {

	expected, err := format.FormatBytes([]byte(testFeature))

	if err != nil {
		t.Fatalf("Failed to format feature, %v", err)
	}

	m.expectOutput(t, expected, "wof_format", testFeature)
	m.expectError(t, "failed to unmarshal", "wof_format", "not json")

	// An address which was not returned by wof_alloc
	status, body := m.result(t, m.invoke(t, "wof_format", 1, 1))

	if status != 1 || !strings.Contains(string(body), "Invalid input address") {
		t.Errorf("Expected an invalid address error, got status %d and '%s'", status, body)
	}
}

func checkExport(t *testing.T, m *wasiModule) {

	expected, err := export.PrepareWithoutTimestamps(t.Context(), []byte(testFeature))

	if err != nil {
		t.Fatalf("Failed to prepare feature, %v", err)
	}

	m.expectOutput(t, expected, "wof_prepare_feature", testFeature)

	no_id := strings.Replace(testFeature, `"wof:id": 101736545,`, "", 1)
	m.expectError(t, "wof:id", "wof_prepare_feature", no_id)
}

func checkValidate(t *testing.T, m *wasiModule) {

	opts := validate.DefaultValidateOptions()
	err := validate.ValidateWithOptions([]byte(testFeature), opts)

	if err != nil {
		t.Fatalf("Expected test feature to be valid, %v", err)
	}

	m.expectOutput(t, []byte{}, "wof_validate", testFeature)

	invalid := strings.Replace(testFeature, `"locality"`, `"bogus"`, 1)
	m.expectError(t, "placetype", "wof_validate", invalid)
}

func checkPlacetypes(t *testing.T, m *wasiModule) {

	roles := []string{"common", "optional"}

	expect := func(body []byte, err error) []byte {

		t.Helper()

		if err != nil {
			t.Fatalf("Failed to derive expected output, %v", err)
		}

		return body
	}

	m.expectOutput(t, expect(placetypes.List()), "wof_placetypes")
	m.expectOutput(t, []byte("true"), "wof_placetypes_is_valid", "locality")
	m.expectOutput(t, []byte("false"), "wof_placetypes_is_valid", "bogus")
	m.expectOutput(t, expect(placetypes.Children("region")), "wof_placetypes_children", "region")
	m.expectOutput(t, expect(placetypes.Descendants("region", nil)), "wof_placetypes_descendants", "region", "")
	m.expectOutput(t, expect(placetypes.Descendants("region", roles)), "wof_placetypes_descendants", "region", "common,optional")
	m.expectOutput(t, expect(placetypes.Ancestors("locality", nil)), "wof_placetypes_ancestors", "locality", "")
	m.expectOutput(t, expect(placetypes.Ancestors("locality", roles)), "wof_placetypes_ancestors", "locality", "common,optional")
	m.expectError(t, "Invalid placetype", "wof_placetypes_children", "bogus")
}

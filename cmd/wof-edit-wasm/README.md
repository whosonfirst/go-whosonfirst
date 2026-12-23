## wof-edit-wasm

Registers JavaScript functions for preparing, formatting, and validating records and looking up placetypes in the wof editor.

This is a WebAssembly (`GOOS=js GOARCH=wasm`, `-tags wasmjs`) binary and does not accept command-line flags (`-h`). It registers the following JavaScript global function(s):

- `wof_prepare_feature`
- `wof_placetypes`
- `wof_placetypes_is_valid`
- `wof_placetypes_children`
- `wof_placetypes_descendants`
- `wof_placetypes_ancestors`
- `wof_format`
- `wof_validate`

Do not build this with TinyGo: it includes the `format` and `export` packages, so it panics when loaded, pending an upstream change to the MongoDB BSON package ([why](../../wasm/README.md#why-format-and-export-are-not-built-with-tinygo)).

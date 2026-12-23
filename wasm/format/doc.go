// Package format exposes the Who's On First GeoJSON formatter to WebAssembly hosts: JavaScript (with the "wasmjs" build
// tag) and WASI (with the wasip1 target).
//
// Do not compile this package with TinyGo: the result panics when it is loaded, pending an upstream change to the
// MongoDB BSON package. See wasm/README.md.
package format

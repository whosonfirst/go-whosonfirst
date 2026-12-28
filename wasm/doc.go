// Package wasm is the root of the Who's On First WebAssembly packages. Each sub-package exposes one area of this module
// to hosts outside of Go:
//
//   - wasm/export prepares features (records) for storage.
//   - wasm/format formats Who's On First GeoJSON documents.
//   - wasm/placetypes lists placetypes and follows their relationships.
//   - wasm/validate validates features (records).
//
// Each sub-package can be compiled two ways. With the "wasmjs" build tag (GOOS=js GOARCH=wasm, or TinyGo's "wasm"
// target) it provides `syscall/js` functions returning JavaScript Promises. With the wasip1 target (WASI preview 1) it
// exports plain WebAssembly functions which can be called from any language with a WebAssembly runtime. The ABI for
// those functions is documented in the README.md file in this directory.
//
// The format and export packages must not be compiled with TinyGo: the result panics when it is loaded, pending an
// upstream change to the MongoDB BSON package. The README.md file explains why.
package wasm

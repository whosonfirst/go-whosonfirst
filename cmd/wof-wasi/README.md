## wof-wasi

A WASI (preview 1) reactor module which exports all of the functions for preparing, formatting and validating records and looking up placetypes.

Build it with `make wasip1`, which writes `wasm/dist/wof.wasm`. It must be compiled with the standard Go toolchain: it includes the `format` and `export` packages, so TinyGo builds panic when loaded, pending an upstream change to the MongoDB BSON package ([why](../../wasm/README.md#why-format-and-export-are-not-built-with-tinygo)). The ABI is documented in [wasm/README.md](../../wasm/README.md).

## wof-export-wasi

A WASI (preview 1) reactor module which exports `wof_prepare_feature`. Records must already have a `wof:id` property.

Build it with `make wasip1`, which writes `wasm/dist/wof_export.wasm`. It must be compiled with the standard Go toolchain: TinyGo builds panic when loaded, pending an upstream change to the MongoDB BSON package ([why](../../wasm/README.md#why-format-and-export-are-not-built-with-tinygo)). See [wasm/README.md](../../wasm/README.md).

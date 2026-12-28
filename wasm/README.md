# wasm

WebAssembly bindings for this module.

| Package | Description |
| --- | --- |
| [export](export) | Prepare records for storage. |
| [format](format) | Format Who's On First GeoJSON documents. |
| [placetypes](placetypes) | List placetypes and follow their relationships. |
| [validate](validate) | Validate records. |

Each package has two sets of bindings:

* `syscall/js` functions returning JavaScript Promises, built with the `wasmjs` tag. These are used by the `cmd/wof-*-wasm` commands.
* WASI (preview 1) exports, built with the `wasip1` target. These are used by the `cmd/wof-*-wasi` commands and can be called from any language with a WebAssembly runtime, for example JavaScript, Python, Rust, Swift or Java.

## Building WASI modules

```
make wasip1
```

This uses the standard Go toolchain and writes the following modules to `wasm/dist`:

| Module | Exports |
| --- | --- |
| `wof.wasm` | Everything. |
| `wof_export.wasm` | `wof_prepare_feature` |
| `wof_format.wasm` | `wof_format` |
| `wof_placetypes.wasm` | `wof_placetypes` and the `wof_placetypes_*` functions |
| `wof_validate.wasm` | `wof_validate` |

```
make wasip1-tinygo
```

This builds smaller versions of `wof_placetypes.wasm` and `wof_validate.wasm` with TinyGo, replacing the ones above.

### Why `format` and `export` are not built with TinyGo

Do not use TinyGo to build anything which includes the `format` or `export` packages: `wof_format.wasm`, `wof_export.wasm`, the combined `wof.wasm` or the `syscall/js` commands which use them. They compile, but panic as soon as they are loaded:

```
panic: The capacity of kindEncoderCache is too small.
```

Both packages depend on `github.com/paulmach/orb/geojson`, which imports the MongoDB BSON package (`go.mongodb.org/mongo-driver/v2/bson`). BSON sizes two internal arrays, which are indexed by `reflect.Kind`, as `reflect.UnsafePointer + 1`. That covers every kind in the standard Go toolchain, but TinyGo numbers kinds differently and `UnsafePointer` is not the last one, so the arrays are too small and a check made when the package is initialized fails.

This is pending an upstream change to the MongoDB Go driver (or to `orb`, to make its BSON support optional). The restriction should be revisited once one of those has been released and vendored here.

## Testing

```
go test ./wasm/...
```

This builds each WASI command, loads the module with [wazero](https://wazero.io) and calls its functions, comparing the results with those of the equivalent Go code. The TinyGo modules are also tested if `tinygo` is installed. Use `-short` to skip building modules.

## ABI

Every module is a WASI "reactor": there is no `main` function to run. The only imports are from `wasi_snapshot_preview1`, so any runtime which implements that can load them.

A host must:

1. Instantiate the module with WASI imports.
2. Call `_initialize` once, before anything else.
3. Check that `wof_abi_version()` returns `1`.

All arguments and results are 32-bit or 64-bit integers. Strings are UTF-8 and are passed through the module's exported `memory`.

| Function | Description |
| --- | --- |
| `wof_abi_version() -> u32` | The version of this ABI. |
| `wof_alloc(size: u32) -> u32` | Reserve a buffer and return its address. |
| `wof_free(ptr: u32)` | Release a buffer. |

### Calling a function

For each string argument, call `wof_alloc`, write the bytes to `memory` at the returned address and pass the address and length to the function.

Every function below returns a `u64` describing a result buffer: the address is in the high 32 bits and the length in the low 32 bits. The first byte of the buffer is the status, `0` for success or `1` for an error. The remaining bytes are the output or the error message.

After copying the result, call `wof_free` for the result buffer and for every argument buffer.

Some runtimes treat all integers as signed, so results may need to be converted to unsigned values before they are unpacked. In JavaScript a `u64` is returned as a `BigInt`. Allocating can grow `memory`, so hosts which hold a view of it must create a new one after each call to the module.

### Functions

| Function | Arguments | Output |
| --- | --- | --- |
| `wof_format` | GeoJSON document | The formatted document. |
| `wof_prepare_feature` | GeoJSON feature | The prepared feature. |
| `wof_validate` | GeoJSON feature | Empty. Invalid features return an error. |
| `wof_placetypes` | None | A JSON list of all placetypes. |
| `wof_placetypes_is_valid` | Name | `true` or `false` |
| `wof_placetypes_children` | Name | A JSON list of placetypes. |
| `wof_placetypes_descendants` | Name, roles | A JSON list of placetypes. |
| `wof_placetypes_ancestors` | Name, roles | A JSON list of placetypes. |

Each argument is passed as two values, its address and its length. For example `wof_placetypes_ancestors` takes four: the address and length of the name followed by the address and length of the roles.

Roles are a comma-separated list, which may be empty. They are only applied when more than one is given.

Lists of placetypes are returned in the same order every time.

`wof_validate` uses the default validation options.

### Limitations

* `wof_prepare_feature` requires a `wof:id` property, because new identifiers can not be minted from WebAssembly. It does not update timestamps.
* A module instance must not be called from more than one thread at a time. Use one instance per thread.
* If a call traps, discard the instance and create a new one.

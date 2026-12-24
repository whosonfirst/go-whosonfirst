# wasm

To rebuild the `wof_edit.wasm` binary run the following from the root of this repository:

```
$> GOOS=js GOARCH=wasm \
	go build -mod vendor -ldflags="-s -w" -tags wasmjs \
	-o wof/edit/static/wasm/wof_edit.wasm \
	cmd/wof-edit-wasm/main.go
```

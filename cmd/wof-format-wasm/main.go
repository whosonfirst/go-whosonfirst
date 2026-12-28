//go:build wasmjs
package main

import (
	"log"
	"syscall/js"

	wasm "github.com/whosonfirst/go-whosonfirst/v5/wasm/format"
)

func main() {

	format_func := wasm.FormatFunc()
	defer format_func.Release()

	js.Global().Set("wof_format", format_func)

	c := make(chan struct{}, 0)

	log.Println("wof_format function initialized")
	<-c
}

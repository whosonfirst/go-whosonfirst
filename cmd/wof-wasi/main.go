//go:build wasip1

package main

import (
	_ "github.com/whosonfirst/go-whosonfirst/v5/wasm/export"
	_ "github.com/whosonfirst/go-whosonfirst/v5/wasm/format"
	_ "github.com/whosonfirst/go-whosonfirst/v5/wasm/placetypes"
	_ "github.com/whosonfirst/go-whosonfirst/v5/wasm/validate"
)

// main is required by the compiler but is not run: hosts initialize the module and call its exported functions.
func main() {}

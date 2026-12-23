//go:build wasmjs

package format

import (
	"fmt"
	"syscall/js"

	wof_format "github.com/whosonfirst/go-whosonfirst/v5/format"
)

// FormatFunc returns a `js.Func` that takes a Who's On First GeoJSON string as its first argument and returns a Promise.
// The Promise resolves with the formatted string. If formatting fails the error is printed to standard output and the
// Promise is rejected.
func FormatFunc() js.Func {

	return js.FuncOf(func(this js.Value, args []js.Value) interface{} {

		feature_str := args[0].String()

		handler := js.FuncOf(func(this js.Value, args []js.Value) interface{} {

			resolve := args[0]
			reject := args[1]

			feature_fmt, err := wof_format.FormatBytes([]byte(feature_str))

			if err != nil {
				msg := fmt.Sprintf("Failed to format feature, %v", err)
				fmt.Println(msg)
				reject.Invoke(msg)
				return nil
			}

			resolve.Invoke(string(feature_fmt))
			return nil
		})

		promiseConstructor := js.Global().Get("Promise")
		return promiseConstructor.New(handler)
	})
}

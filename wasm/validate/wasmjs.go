//go:build wasmjs

package validate

import (
	"fmt"
	"syscall/js"

	wof_validate "github.com/whosonfirst/go-whosonfirst/v5/validate"
)

// ValidateFunc returns a JavaScript function that takes a GeoJSON string and returns a Promise. The Promise
// resolves if the data passes validate.ValidateWithOptions using 'opts' and is rejected with an error message otherwise.
func ValidateFunc(opts *wof_validate.Options) js.Func {

	return js.FuncOf(func(this js.Value, args []js.Value) interface{} {

		geojson_data := args[0].String()

		handler := js.FuncOf(func(this js.Value, args []js.Value) interface{} {

			resolve := args[0]
			reject := args[1]

			go func() {

				err := wof_validate.ValidateWithOptions([]byte(geojson_data), opts)

				if err != nil {
					reject.Invoke(fmt.Sprintf("Failed to export data, %v", err))
					return
				}

				resolve.Invoke()
			}()

			return nil
		})

		promiseConstructor := js.Global().Get("Promise")
		return promiseConstructor.New(handler)
	})
}


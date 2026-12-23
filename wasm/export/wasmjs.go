//go:build wasmjs

package export

import (
	"context"
        "fmt"
        "syscall/js"
)

// PrepareWithoutTimestampsFunc returns a JavaScript function that takes a feature (string) and returns a Promise resolving to
// that feature prepared (as an alternate geometry or regular feature as appropriate) without timestamps. On error the message
// is printed to standard output and the Promise is rejected.
func PrepareWithoutTimestampsFunc() js.Func {

        return js.FuncOf(func(this js.Value, args []js.Value) interface{} {

                feature_str := args[0].String()

                handler := js.FuncOf(func(this js.Value, args []js.Value) interface{} {

			ctx := context.Background()
			
                        resolve := args[0]
                        reject := args[1]

			feature := []byte(feature_str)

			feature_prepped, err := PrepareWithoutTimestamps(ctx, feature)
			
                        if err != nil {
                                msg := fmt.Sprintf("Failed to prepare feature, %v", err)
                                fmt.Println(msg)
                                reject.Invoke(msg)
                                return nil
                        }

                        resolve.Invoke(string(feature_prepped))
                        return nil
                })

                promiseConstructor := js.Global().Get("Promise")
                return promiseConstructor.New(handler)
        })
}

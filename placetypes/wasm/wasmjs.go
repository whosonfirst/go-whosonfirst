//go:build wasmjs

package wasm

import (
	"syscall/js"
	"encoding/json/v2"
	"fmt"
	
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
)

// PlacetypesFunc returns a JavaScript function that returns a Promise resolving to the JSON-encoded list of all
// placetypes, or rejecting if they can not be derived or encoded.
func PlacetypesFunc() js.Func {

	return js.FuncOf(func(this js.Value, args []js.Value) interface{} {

		handler := js.FuncOf(func(this js.Value, args []js.Value) interface{} {

			resolve := args[0]
			reject := args[1]
			
			pt, err := placetypes.Placetypes()
			
			if err != nil {
				msg := fmt.Sprintf("Failed to derive placetypes, %v", err)
				fmt.Println(msg)
				reject.Invoke(msg)
				return nil
			}
			
			enc_pt, err := json.Marshal(pt, json.Deterministic(true))
			
			if err != nil {
				msg := fmt.Sprintf("Failed to encode placetypes, %v", err)
				fmt.Println(msg)
				reject.Invoke(msg)
				return nil
			}
			
			resolve.Invoke(string(enc_pt))
			return nil		
		})
			
		promiseConstructor := js.Global().Get("Promise")
		return promiseConstructor.New(handler)
	})
}

// IsValidPlacetypeFunc returns a JavaScript function that takes a placetype name and returns a Promise which
// resolves if the name is a valid placetype and is rejected otherwise.
func IsValidPlacetypeFunc() js.Func {

	return js.FuncOf(func(this js.Value, args []js.Value) interface{} {

		pt_name := args[0].String()
		
		handler := js.FuncOf(func(this js.Value, args []js.Value) interface{} {

			resolve := args[0]
			reject := args[1]

			if !placetypes.IsValidPlacetype(pt_name){
				reject.Invoke("Invalid placetype")
				return nil
			}
						
			resolve.Invoke()
			return nil		
		})
			
		promiseConstructor := js.Global().Get("Promise")
		return promiseConstructor.New(handler)
	})
}

// ChildrenFunc returns a JavaScript function that takes a placetype name and returns a Promise resolving to the
// JSON-encoded children of that placetype. It is rejected if the placetype is unknown.
func ChildrenFunc() js.Func {

	return js.FuncOf(func(this js.Value, args []js.Value) interface{} {

		pt_name := args[0].String()
		
		handler := js.FuncOf(func(this js.Value, args []js.Value) interface{} {

			resolve := args[0]
			reject := args[1]

			pt, err := placetypes.GetPlacetypeByName(pt_name)
			
			if err != nil {
				reject.Invoke(fmt.Sprintf("Invalid placetype, %v", err))
				return nil
			}

			ch := placetypes.Children(pt)
			enc_ch, err := json.Marshal(ch, json.Deterministic(true))

			if err != nil {
				reject.Invoke(fmt.Sprintf("Failed to marshal response, %v", err))
				return nil
			}
			
			resolve.Invoke(string(enc_ch))
			return nil		
		})
			
		promiseConstructor := js.Global().Get("Promise")
		return promiseConstructor.New(handler)
	})
}

// DescendantsFunc returns a JavaScript function that takes a placetype name, and optionally role names, and returns a
// Promise resolving to the JSON-encoded descendants of that placetype. Roles are only applied when more than one is
// given. It is rejected if the placetype is unknown.
func DescendantsFunc() js.Func {

	return js.FuncOf(func(this js.Value, args []js.Value) interface{} {

		pt_name := args[0].String()
		roles := make([]string, 0)

		if len(args) > 1 {

			for _, a := range args[1:] {
				roles = append(roles, a.String())
			}
		}
		
		handler := js.FuncOf(func(this js.Value, args []js.Value) interface{} {

			resolve := args[0]
			reject := args[1]

			pt, err := placetypes.GetPlacetypeByName(pt_name)
			
			if err != nil {
				reject.Invoke(fmt.Sprintf("Invalid placetype, %v", err))
				return nil
			}

			var d []*placetypes.WOFPlacetype
			
			if len(roles) > 1 {
				d = placetypes.DescendantsForRoles(pt, roles)
			} else {
				d = placetypes.Descendants(pt)
			}
			
			enc_d, err := json.Marshal(d, json.Deterministic(true))

			if err != nil {
				reject.Invoke(fmt.Sprintf("Failed to marshal response, %v", err))
				return nil
			}
			
			resolve.Invoke(string(enc_d))
			return nil		
		})
			
		promiseConstructor := js.Global().Get("Promise")
		return promiseConstructor.New(handler)
	})
}

// AncestorsFunc returns a JavaScript function that takes a placetype name, and optionally role names, and returns a
// Promise resolving to the JSON-encoded ancestors of that placetype. Roles are only applied when more than one is
// given. It is rejected if the placetype is unknown.
func AncestorsFunc() js.Func {

	return js.FuncOf(func(this js.Value, args []js.Value) interface{} {

		pt_name := args[0].String()
		roles := make([]string, 0)

		if len(args) > 1 {

			for _, a := range args[1:] {
				roles = append(roles, a.String())
			}
		}
		
		handler := js.FuncOf(func(this js.Value, args []js.Value) interface{} {

			resolve := args[0]
			reject := args[1]

			pt, err := placetypes.GetPlacetypeByName(pt_name)
			
			if err != nil {
				reject.Invoke(fmt.Sprintf("Invalid placetype, %v", err))
				return nil
			}

			var d []*placetypes.WOFPlacetype
			
			if len(roles) > 1 {
				d = placetypes.AncestorsForRoles(pt, roles)
			} else {
				d = placetypes.Ancestors(pt)
			}
			
			enc_d, err := json.Marshal(d, json.Deterministic(true))

			if err != nil {
				reject.Invoke(fmt.Sprintf("Failed to marshal response, %v", err))
				return nil
			}
			
			resolve.Invoke(string(enc_d))
			return nil		
		})
			
		promiseConstructor := js.Global().Get("Promise")
		return promiseConstructor.New(handler)
	})
}


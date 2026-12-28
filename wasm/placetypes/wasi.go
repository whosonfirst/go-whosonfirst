//go:build wasip1

package placetypes

import (
	"strconv"
	"strings"

	wof_placetypes "github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	"github.com/whosonfirst/go-whosonfirst/v5/wasm/internal/abi"
)

// listPlacetypes is the WASI form of List. It takes no input.
//
//go:wasmexport wof_placetypes
func listPlacetypes() uint64 {
	return abi.Call(List)
}

// isValidPlacetype outputs "true" if the input is the name of a valid placetype and "false" if not.
//
//go:wasmexport wof_placetypes_is_valid
func isValidPlacetype(ptr uint32, length uint32) uint64 {

	return abi.Call(func() ([]byte, error) {

		name, err := abi.Input(ptr, length)

		if err != nil {
			return nil, err
		}

		is_valid := wof_placetypes.IsValidPlacetype(string(name))
		return []byte(strconv.FormatBool(is_valid)), nil
	})
}

// children is the WASI form of Children. The input is a placetype name.
//
//go:wasmexport wof_placetypes_children
func children(ptr uint32, length uint32) uint64 {

	return abi.Call(func() ([]byte, error) {

		name, err := abi.Input(ptr, length)

		if err != nil {
			return nil, err
		}

		return Children(string(name))
	})
}

// descendants is the WASI form of Descendants. The inputs are a placetype name and a comma-separated list of roles,
// which may be empty.
//
//go:wasmexport wof_placetypes_descendants
func descendants(name_ptr uint32, name_length uint32, roles_ptr uint32, roles_length uint32) uint64 {

	return abi.Call(func() ([]byte, error) {

		name, roles, err := relativesInput(name_ptr, name_length, roles_ptr, roles_length)

		if err != nil {
			return nil, err
		}

		return Descendants(name, roles)
	})
}

// ancestors is the WASI form of Ancestors. The inputs are a placetype name and a comma-separated list of roles, which
// may be empty.
//
//go:wasmexport wof_placetypes_ancestors
func ancestors(name_ptr uint32, name_length uint32, roles_ptr uint32, roles_length uint32) uint64 {

	return abi.Call(func() ([]byte, error) {

		name, roles, err := relativesInput(name_ptr, name_length, roles_ptr, roles_length)

		if err != nil {
			return nil, err
		}

		return Ancestors(name, roles)
	})
}

// relativesInput reads the placetype name and roles passed to descendants and ancestors.
func relativesInput(name_ptr uint32, name_length uint32, roles_ptr uint32, roles_length uint32) (string, []string, error) {

	name, err := abi.Input(name_ptr, name_length)

	if err != nil {
		return "", nil, err
	}

	str_roles, err := abi.Input(roles_ptr, roles_length)

	if err != nil {
		return "", nil, err
	}

	roles := make([]string, 0)

	if len(str_roles) > 0 {
		roles = strings.Split(string(str_roles), ",")
	}

	return string(name), roles, nil
}

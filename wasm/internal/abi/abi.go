//go:build wasip1

package abi

import (
	"fmt"
	"unsafe"
)

// Version is the version of the ABI. It changes when hosts need to be updated.
const Version uint32 = 1

// StatusOK is the first byte of a successful result.
const StatusOK byte = 0

// StatusError is the first byte of a failed result.
const StatusError byte = 1

// buffers holds every buffer shared with the host, keyed by address. This keeps the garbage collector from reclaiming
// them until the host calls wof_free.
var buffers = make(map[uint32][]byte)

// version returns the ABI version.
//
//go:wasmexport wof_abi_version
func version() uint32 {
	return Version
}

// alloc reserves a buffer of 'size' bytes and returns its address.
//
//go:wasmexport wof_alloc
func alloc(size uint32) uint32 {

	// Always reserve at least one byte so that every buffer has a unique address
	capacity := max(size, 1)

	buf := make([]byte, size, capacity)
	ptr := uint32(uintptr(unsafe.Pointer(unsafe.SliceData(buf))))

	buffers[ptr] = buf
	return ptr
}

// free releases the buffer at 'ptr'. Unknown addresses are ignored.
//
//go:wasmexport wof_free
func free(ptr uint32) {
	delete(buffers, ptr)
}

// Input returns a copy of the first 'length' bytes of the buffer at 'ptr', which the host must have reserved with
// wof_alloc.
func Input(ptr uint32, length uint32) ([]byte, error) {

	buf, ok := buffers[ptr]

	if !ok {
		return nil, fmt.Errorf("Invalid input address %d", ptr)
	}

	if length > uint32(len(buf)) {
		return nil, fmt.Errorf("Invalid input length %d, buffer is %d bytes", length, len(buf))
	}

	body := make([]byte, length)
	copy(body, buf)

	return body, nil
}

// Call invokes 'fn' and encodes its output, or its error, as a result buffer. It returns the address and length of that
// buffer packed in a uint64.
func Call(fn func() ([]byte, error)) (result uint64) {

	defer func() {

		r := recover()

		if r != nil {
			result = encode(StatusError, fmt.Appendf(nil, "Unexpected error, %v", r))
		}
	}()

	body, err := fn()

	if err != nil {
		return encode(StatusError, []byte(err.Error()))
	}

	return encode(StatusOK, body)
}

// encode copies 'status' and 'body' to a new buffer and returns its packed address and length.
func encode(status byte, body []byte) uint64 {

	length := uint32(len(body)) + 1
	ptr := alloc(length)

	buf := buffers[ptr]
	buf[0] = status
	copy(buf[1:], body)

	return uint64(ptr)<<32 | uint64(length)
}

// Package abi implements the memory management and result encoding shared by the functions which the wasm packages
// export to WASI (wasip1) hosts.
//
// WebAssembly functions can only exchange numbers, so strings are passed through the module's linear memory. A host
// calls wof_alloc to reserve a buffer, writes its input there and passes the buffer's address and length to a function.
// The function returns a uint64 holding the address (high 32 bits) and length (low 32 bits) of a result buffer. The
// first byte of the result buffer is a status (0 for success, 1 for an error) and the remaining bytes are the output or
// the error message. The host releases both the input and result buffers with wof_free.
package abi

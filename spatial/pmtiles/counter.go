//go:build pmtiles

package pmtiles

// Simple package to manage atomic counters in a map (dictionary) until something
// like is added to the default sync or sync/atomic packages.
// If anything begged to use generics it is this...

import (
	"sync"
)

// Counter maintains named int32 counters, guarded by a mutex.
type Counter struct {
	// lookup maps counter names to their values.
	lookup map[string]int32
	// mu guards lookup.
	mu *sync.RWMutex
}

// NewCounter returns a new, empty, Counter.
func NewCounter() *Counter {

	lookup := make(map[string]int32)
	mu := new(sync.RWMutex)

	c := &Counter{
		lookup: lookup,
		mu:     mu,
	}

	return c
}

// Count returns the current value of the counter for key, or 0 if it does not exist.
func (c *Counter) Count(key string) int32 {

	c.mu.Lock()
	defer c.mu.Unlock()

	v, ok := c.lookup[key]

	if !ok {
		v = int32(0)
	}

	return v
}

// Increment adds i to the counter for key and returns the new value. If the result would be negative the counter is reset to 0.
func (c *Counter) Increment(key string, i int32) int32 {

	c.mu.Lock()
	defer c.mu.Unlock()

	v, ok := c.lookup[key]

	if !ok {
		v = int32(0)
	}

	new_v := v + i

	if new_v < 0 {
		delete(c.lookup, key)
		new_v = 0
	}

	c.lookup[key] = new_v
	return new_v
}

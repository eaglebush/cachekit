package cachekit

import "reflect"

// Cache interface for cache
type Cache interface {

	// Set a value to a key
	// exp is in milliseconds
	Set(key string, value []byte, exp int) error

	// Set a value to a key.
	// exp is in milliseconds
	// If whenNotExists is true, return error if the key exists.
	// If whenNotExists is false, return error when the key does not exist
	SetCond(key string, value []byte, exp int, whenNotExists bool) error

	// Get the value by a key
	Get(dst []byte, key string) []byte

	// Get the value by a key. Return error when it encounters an error
	GetWithErr(key string) ([]byte, error)

	// Delete keys by pattern
	Del(keyPattern string) error

	// Check if the key exists
	Has(key string) bool

	// Increment the value by key
	Incr(key string) int

	// Decrement the value by key
	Decr(key string) int

	// Reset the key
	Reset()

	// List current keys
	ListKeys() []string

	// Expire the entry by key
	// exp is in milliseconds
	Expire(key string, exp int)
}

// OK checks if the cache is not nil
func OK(c Cache) bool {
	return !isInterfaceNil(c)
}

// isInterfaceNil checks if an interface is nil
func isInterfaceNil(i any) bool {
	if i == nil {
		return true
	}
	iv := reflect.ValueOf(i)
	if !iv.IsValid() {
		return true
	}
	switch iv.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Func, reflect.Interface:
		return iv.IsNil()
	default:
		return false
	}
}

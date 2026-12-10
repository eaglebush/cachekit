package json

import (
	"encoding/json"
	"errors"
	"reflect"

	ck "github.com/eaglebush/cachekit"
	"github.com/golang/groupcache/singleflight"
)

var (
	sf singleflight.Group
)

var (
	ErrCacheNotSet       error = errors.New("cache not set")
	ErrCacheKeyNotSet    error = errors.New("cache key not set")
	ErrCacheKeyNoValue   error = errors.New("cache key has no value")
	ErrCacheLoaderNotSet error = errors.New("loader not set")
	ErrCacheUnexpSFRT    error = errors.New("unexpected singleflight return type")
)

// Get retrieves Json data from cache and converts it to the desired type
func Get[T any](c ck.Cache, key string) (T, error) {
	var data T
	if !ck.OK(c) {
		return data, ErrCacheNotSet
	}
	if key == "" {
		return data, ErrCacheKeyNotSet
	}
	entry, err := c.GetWithErr(key)
	if err != nil {
		return data, err
	}
	if len(entry) == 0 {
		return data, ErrCacheKeyNoValue
	}
	err = json.Unmarshal(entry, &data)
	if err != nil {
		return data, err
	}
	return data, nil
}

// Set converts type to data and saves it in the cache
//
// If the exp is 0, it will use a default of 3 seconds
// If the exp is -1, it will not set an expiration
func Set[T any](c ck.Cache, key string, data T, exp int) error {
	if !ck.OK(c) {
		return ErrCacheNotSet
	}
	if key == "" {
		return ErrCacheKeyNotSet
	}
	entry, err := json.Marshal(data)
	if err != nil {
		return err
	}
	err = c.Set(key, entry, exp)
	if err != nil {
		return err
	}
	return nil
}

// GetOrLoad tries Get first.
// On miss/error (or empty value if allowEmpty=false), it loads via loader once (singleflight),
// then caches via Set and returns.
//
// Parameters:
// - c: Cache
// - key: cache key
// - exp: expiry in milliseconds (same semantics as Set)
// - allowEmpty: if false, empty slices/maps/strings are treated as a miss
// - loader: function that fetches from DB/source
func GetOrLoad[T any](c ck.Cache, key string, exp int, allowEmpty bool, loader func() (T, error)) (T, ck.CacheSource, error) {
	var data T
	if !ck.OK(c) {
		return data, ck.FromNone, ErrCacheNotSet
	}
	if key == "" {
		return data, ck.FromNone, ErrCacheKeyNotSet
	}
	if loader == nil {
		return data, ck.FromNone, ErrCacheLoaderNotSet
	}

	// 1) Fast path
	if v, err := Get[T](c, key); err == nil {
		if allowEmpty || !isEmptyValue(v) {
			return v, ck.FromCache, nil
		}
	}

	// 2) Singleflight per key
	anyVal, err := sf.Do(key,
		func() (any, error) {
			// Double-check cache again after joining singleflight
			if v, err := Get[T](c, key); err == nil {
				if allowEmpty || !isEmptyValue(v) {
					return ck.CacheResult[T]{Val: v, Src: ck.FromCache}, nil
				}
			}

			// Load from source (DB)
			v, loadErr := loader()
			if loadErr != nil {
				return nil, loadErr
			}

			// Cache it
			_ = Set(c, key, v, exp)

			return ck.CacheResult[T]{Val: v, Src: ck.FromLoader}, nil
		})
	if err != nil {
		return data, ck.FromNone, err
	}

	cr, ok := anyVal.(ck.CacheResult[T])
	if !ok {
		return data, ck.FromNone, ErrCacheUnexpSFRT
	}

	return cr.Val, cr.Src, nil
}

// isEmptyValue matches your current pattern: treat empty slices/maps/strings as "no data".
// If you *want empty slices to be valid cache hits*, set allowEmpty=true in CacheGetOrLoadJson.
func isEmptyValue[T any](v T) bool {
	rv := reflect.ValueOf(any(v))
	if !rv.IsValid() {
		return true
	}
	for rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return true
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Pointer:
		return rv.IsNil()
	case reflect.Slice, reflect.Map, reflect.String, reflect.Array:
		return rv.Len() == 0
	default:
		return rv.IsZero()
	}
}

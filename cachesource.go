package cachekit

type CacheSource uint8

const (
	FromNone CacheSource = iota
	FromCache
	FromLoader
)

type CacheResult[T any] struct {
	Val T
	Src CacheSource
}

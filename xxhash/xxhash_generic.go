//go:build !amd64 || !gc || purego || appengine

package xxhash

func Hash64Bytes(p []byte) uint64 {
	return hash64Generic(p)
}

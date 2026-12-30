//go:build !amd64 || !gc || purego || appengine

package xxhash

func hash64(data []byte) uint64 {
	return hash64Generic(data)
}

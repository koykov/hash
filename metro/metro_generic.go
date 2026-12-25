//go:build !amd64 || !gc || purego || appengine

package metro

func hash64(data []byte, seed uint64) uint64 {
	return hash64Generic(data, seed)
}

func hash128(data []byte, seed uint64) [2]uint64 {
	return hash128Generic(data, seed)
}

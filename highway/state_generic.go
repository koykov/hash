//go:build !amd64 || !gc || purego || appengine

package highway

func hash64(data []byte, key Key) uint64 {
	return hash64Generic(data, key)
}

func hash128(data []byte, key Key) [2]uint64 {
	return hash128Generic(data, key)
}

func hash256(data []byte, key Key) [4]uint64 {
	return hash256Generic(data, key)
}

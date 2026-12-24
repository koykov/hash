//go:build amd64 && gc && !purego && !appengine

package highway

const smallLimit = 1024

func smallSSE4(data []byte, key *Key, out *[4]uint64, rounds int) {
	n := len(data) &^ (blocksz - 1)
	off := len(data) - n
	if off == 0 {
		smallHashSSE4(data[:n], key, nil, 0, out, rounds)
		return
	}
	var rem [blocksz]byte
	buildRemainderBlock(&rem, data[n:])
	smallHashSSE4(data[:n], key, &rem, off, out, rounds)
}

func smallAVX2(data []byte, key *Key, out *[4]uint64, rounds int) {
	n := len(data) &^ (blocksz - 1)
	off := len(data) - n
	if off == 0 {
		smallHashAVX2(data[:n], key, nil, 0, out, rounds)
		return
	}
	var rem [blocksz]byte
	buildRemainderBlock(&rem, data[n:])
	smallHashAVX2(data[:n], key, &rem, off, out, rounds)
}

//go:noescape
func smallHashSSE4(blocks []byte, key *Key, rem *[32]byte, off int, out *[4]uint64, rounds int)

//go:noescape
func smallHashAVX2(blocks []byte, key *Key, rem *[32]byte, off int, out *[4]uint64, rounds int)

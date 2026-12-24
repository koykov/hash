//go:build amd64 && gc && !purego && !appengine

package highway

import "golang.org/x/sys/cpu"

var (
	hash64AMD64  func(data []byte, key Key) uint64
	hash128AMD64 func(data []byte, key Key) [2]uint64
	hash256AMD64 func(data []byte, key Key) [4]uint64
)

func init() {
	if cpu.X86.HasAVX2 {
		hash64AMD64 = hash64AVX2
		hash128AMD64 = hash128AVX2
		hash256AMD64 = hash256AVX2
		return
	}
	if cpu.X86.HasSSE41 {
		hash64AMD64 = hash64SSE4
		hash128AMD64 = hash128SSE4
		hash256AMD64 = hash256SSE4
		return
	}
	hash64AMD64 = hash64Generic
	hash128AMD64 = hash128Generic
	hash256AMD64 = hash256Generic
}

func hash64(data []byte, key Key) uint64 {
	return hash64AMD64(data, key)
}

func hash128(data []byte, key Key) [2]uint64 {
	return hash128AMD64(data, key)
}

func hash256(data []byte, key Key) [4]uint64 {
	return hash256AMD64(data, key)
}

func hash64AVX2(data []byte, key Key) uint64 {
	if len(data) <= smallLimit {
		var out [4]uint64
		smallAVX2(data, &key, &out, 4)
		return out[0]
	}
	var state [16]uint64
	initGeneric(&state, key)
	n := len(data) &^ (blocksz - 1)
	if n > 0 {
		updateAVX2(&state, data[:n])
	}
	if n < len(data) {
		var block [blocksz]byte
		off := copy(block[:], data[n:])
		blk := remainderBlockGeneric(&state, &block, off)
		updateAVX2(&state, blk[:])
	}
	finalizeAVX2(&state, 4)
	return state[0] + state[4] + state[8] + state[12]
}

func hash128AVX2(data []byte, key Key) (h [2]uint64) {
	if len(data) <= smallLimit {
		var out [4]uint64
		smallAVX2(data, &key, &out, 6)
		return [2]uint64{out[0], out[1]}
	}
	var state [16]uint64
	initGeneric(&state, key)
	n := len(data) &^ (blocksz - 1)
	if n > 0 {
		updateAVX2(&state, data[:n])
	}
	if n < len(data) {
		var block [blocksz]byte
		off := copy(block[:], data[n:])
		blk := remainderBlockGeneric(&state, &block, off)
		updateAVX2(&state, blk[:])
	}
	finalizeAVX2(&state, 6)
	h[0], h[1] = state[0]+state[6]+state[8]+state[14], state[1]+state[7]+state[9]+state[15]
	return
}

func hash256AVX2(data []byte, key Key) (h [4]uint64) {
	if len(data) <= smallLimit {
		var out [4]uint64
		smallAVX2(data, &key, &out, 10)
		return out
	}
	var state [16]uint64
	initGeneric(&state, key)
	n := len(data) &^ (blocksz - 1)
	if n > 0 {
		updateAVX2(&state, data[:n])
	}
	if n < len(data) {
		var block [blocksz]byte
		off := copy(block[:], data[n:])
		blk := remainderBlockGeneric(&state, &block, off)
		updateAVX2(&state, blk[:])
	}
	finalizeAVX2(&state, 10)
	h[0], h[1] = reduce(state[0]+state[8], state[1]+state[9], state[4]+state[12], state[5]+state[13])
	h[2], h[3] = reduce(state[2]+state[10], state[3]+state[11], state[6]+state[14], state[7]+state[15])
	return
}

func hash64SSE4(data []byte, key Key) uint64 {
	if len(data) <= smallLimit {
		var out [4]uint64
		smallSSE4(data, &key, &out, 4)
		return out[0]
	}
	var state [16]uint64
	initGeneric(&state, key)
	n := len(data) &^ (blocksz - 1)
	if n > 0 {
		updateSSE4(&state, data[:n])
	}
	if n < len(data) {
		var block [blocksz]byte
		off := copy(block[:], data[n:])
		blk := remainderBlockGeneric(&state, &block, off)
		updateSSE4(&state, blk[:])
	}
	finalizeSSE4(&state, 4)
	return state[0] + state[4] + state[8] + state[12]
}

func hash128SSE4(data []byte, key Key) (h [2]uint64) {
	if len(data) <= smallLimit {
		var out [4]uint64
		smallSSE4(data, &key, &out, 6)
		return [2]uint64{out[0], out[1]}
	}
	var state [16]uint64
	initGeneric(&state, key)
	n := len(data) &^ (blocksz - 1)
	if n > 0 {
		updateSSE4(&state, data[:n])
	}
	if n < len(data) {
		var block [blocksz]byte
		off := copy(block[:], data[n:])
		blk := remainderBlockGeneric(&state, &block, off)
		updateSSE4(&state, blk[:])
	}
	finalizeSSE4(&state, 6)
	h[0], h[1] = state[0]+state[6]+state[8]+state[14], state[1]+state[7]+state[9]+state[15]
	return
}

func hash256SSE4(data []byte, key Key) (h [4]uint64) {
	if len(data) <= smallLimit {
		var out [4]uint64
		smallSSE4(data, &key, &out, 10)
		return out
	}
	var state [16]uint64
	initGeneric(&state, key)
	n := len(data) &^ (blocksz - 1)
	if n > 0 {
		updateSSE4(&state, data[:n])
	}
	if n < len(data) {
		var block [blocksz]byte
		off := copy(block[:], data[n:])
		blk := remainderBlockGeneric(&state, &block, off)
		updateSSE4(&state, blk[:])
	}
	finalizeSSE4(&state, 10)
	h[0], h[1] = reduce(state[0]+state[8], state[1]+state[9], state[4]+state[12], state[5]+state[13])
	h[2], h[3] = reduce(state[2]+state[10], state[3]+state[11], state[6]+state[14], state[7]+state[15])
	return
}

//go:noescape
func updateSSE4(state *[16]uint64, data []byte)

//go:noescape
func updateAVX2(state *[16]uint64, data []byte)

//go:noescape
func finalizeSSE4(state *[16]uint64, rounds int)

//go:noescape
func finalizeAVX2(state *[16]uint64, rounds int)

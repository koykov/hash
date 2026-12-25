//go:build amd64 && gc && !purego && !appengine

package metro

import "golang.org/x/sys/cpu"

var (
	k64Vec  = [4]uint64{k64v0, k64v1, k64v2, k64v3}     // loaded by asm
	k128Vec = [4]uint64{k128v0, k128v1, k128v2, k128v3} // loaded by asm

	hash64AMD64  func(data []byte, seed uint64) uint64
	hash128AMD64 func(data []byte, seed uint64) (uint64, uint64)
)

func init() {
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		hash64AMD64 = hash64AVX512
		hash128AMD64 = hash128AVX512
		return
	}
	if cpu.X86.HasAVX2 {
		hash64AMD64 = hash64AVX2
		hash128AMD64 = hash128AVX2
		return
	}
	if cpu.X86.HasSSE41 {
		hash64AMD64 = hash64SSE4
		hash128AMD64 = hash128SSE4
		return
	}
	hash64AMD64 = hash64Generic
	hash128AMD64 = func(data []byte, seed uint64) (uint64, uint64) {
		h := hash128Generic(data, seed)
		return h[0], h[1]
	}
}

func hash64(data []byte, seed uint64) uint64 {
	return callhash64(data, seed, hash64AMD64)
}

func hash128(data []byte, seed uint64) [2]uint64 {
	return callhash128(data, seed, hash128AMD64)
}

func callhash64(data []byte, seed uint64, fn func([]byte, uint64) uint64) uint64 {
	if len(data) >= 32 {
		return fn(data, seed)
	}
	h := (seed + k64v2) * k64v0
	if len(data) >= 16 {
		v0 := h + (leu64(data[:8]) * k64v2)
		v0 = rotr(v0, 29) * k64v3
		v1 := h + (leu64(data[8:16]) * k64v2)
		v1 = rotr(v1, 29) * k64v3
		v0 ^= rotr(v0*k64v0, 21) + v1
		v1 ^= rotr(v1*k64v3, 21) + v0
		h += v1
		data = data[16:]
	}
	if len(data) >= 8 {
		h += leu64(data[:8]) * k64v3
		h ^= rotr(h, 55) * k64v1
		data = data[8:]
	}
	if len(data) >= 4 {
		h += leu32(data[:4]) * k64v3
		h ^= rotr(h, 26) * k64v1
		data = data[4:]
	}
	if len(data) >= 2 {
		h += leu16(data[:2]) * k64v3
		data = data[2:]
		h ^= rotr(h, 48) * k64v1
	}
	if len(data) >= 1 {
		h += uint64(data[0]) * k64v3
		h ^= rotr(h, 37) * k64v1
	}
	h ^= rotr(h, 28)
	h *= k64v0
	h ^= rotr(h, 29)
	return h
}

func callhash128(data []byte, seed uint64, fn func(data []byte, seed uint64) (uint64, uint64)) [2]uint64 {
	h0, h1 := fn(data, seed)
	return [2]uint64{h0, h1}
}

//go:noescape
func hash64AVX512(data []byte, seed uint64) uint64

//go:noescape
func hash128AVX512(data []byte, seed uint64) (uint64, uint64)

//go:noescape
func hash64AVX2(data []byte, seed uint64) uint64

//go:noescape
func hash128AVX2(data []byte, seed uint64) (uint64, uint64)

//go:noescape
func hash64SSE4(data []byte, seed uint64) uint64

//go:noescape
func hash128SSE4(data []byte, seed uint64) (uint64, uint64)

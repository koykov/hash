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
	return hash64AMD64(data, seed)
}

func hash128(data []byte, seed uint64) [2]uint64 {
	h0, h1 := hash128AMD64(data, seed)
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

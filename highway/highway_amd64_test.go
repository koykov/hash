//go:build amd64 && gc && !purego && !appengine

package highway

import "golang.org/x/sys/cpu"

func init() {
	if cpu.X86.HasSSE41 {
		hash64Impls = append(hash64Impls, hash64Impl{name: "sse4", fn: hash64SSE4})
		hash128Impls = append(hash128Impls, hash128Impl{name: "sse4", fn: hash128SSE4})
		hash256Impls = append(hash256Impls, hash256Impl{name: "sse4", fn: hash256SSE4})
	}
	if cpu.X86.HasAVX2 {
		hash64Impls = append(hash64Impls, hash64Impl{name: "avx2", fn: hash64AVX2})
		hash128Impls = append(hash128Impls, hash128Impl{name: "avx2", fn: hash128AVX2})
		hash256Impls = append(hash256Impls, hash256Impl{name: "avx2", fn: hash256AVX2})
	}
}

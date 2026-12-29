//go:build amd64 && gc && !purego && !appengine

package metro

import (
	"testing"

	"golang.org/x/sys/cpu"
)

func testHash64Arch(t *testing.T, testfn func(*testing.T, func([]byte, uint64) uint64)) {
	if cpu.X86.HasSSE41 {
		t.Run("sse4", func(t *testing.T) { testfn(t, hash64SSE4) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfn(t, hash64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testfn(t, hash64AVX512) })
	}
}

func testHash128Arch(t *testing.T, testfn func(*testing.T, func([]byte, uint64) (uint64, uint64))) {
	if cpu.X86.HasSSE41 {
		t.Run("sse4", func(t *testing.T) { testfn(t, hash128SSE4) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfn(t, hash128AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testfn(t, hash128AVX512) })
	}
}

func benchHash64Arch(b *testing.B, benchfn func(*testing.B, func([]byte, uint64) uint64)) {
	if cpu.X86.HasSSE41 {
		b.Run("sse4", func(b *testing.B) { benchfn(b, hash64SSE4) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfn(b, hash64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchfn(b, hash64AVX512) })
	}
}

func benchHash128Arch(b *testing.B, benchfn func(*testing.B, func([]byte, uint64) (uint64, uint64))) {
	if cpu.X86.HasSSE41 {
		b.Run("sse4", func(b *testing.B) { benchfn(b, hash128SSE4) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfn(b, hash128AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchfn(b, hash128AVX512) })
	}
}

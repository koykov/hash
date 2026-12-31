//go:build amd64 && gc && !purego && !appengine

package metro

import (
	"testing"

	"golang.org/x/sys/cpu"
)

func TestHash64AMD64(t *testing.T) {
	if cpu.X86.HasSSE41 {
		t.Run("sse4", func(t *testing.T) { testfn64(t, hash64SSE4) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfn64(t, hash64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testfn64(t, hash64AVX512) })
	}
}

func TestHash128AMD64(t *testing.T) {
	if cpu.X86.HasSSE41 {
		t.Run("sse4", func(t *testing.T) { testfn128(t, hash128SSE4) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfn128(t, hash128AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testfn128(t, hash128AVX512) })
	}
}

func BenchmarkHash64AMD64(b *testing.B) {
	if cpu.X86.HasSSE41 {
		b.Run("sse4", func(b *testing.B) { benchfn64(b, hash64SSE4) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfn64(b, hash64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchfn64(b, hash64AVX512) })
	}
}

func BenchmarkHash128AMD64(b *testing.B) {
	if cpu.X86.HasSSE41 {
		b.Run("sse4", func(b *testing.B) { benchfn128(b, hash128SSE4) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfn128(b, hash128AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchfn128(b, hash128AVX512) })
	}
}

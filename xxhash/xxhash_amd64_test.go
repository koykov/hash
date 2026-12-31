//go:build amd64 && gc && !purego && !appengine

package xxhash

import (
	"testing"

	"golang.org/x/sys/cpu"
)

func TestHash64AMD64(t *testing.T) {
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfn(t, hash64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testfn(t, hash64AVX512) })
	}
}

func BenchmarkHash64AMD64(b *testing.B) {
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfn(b, hash64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchfn(b, hash64AVX512) })
	}
}

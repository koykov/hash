package xxhash

import (
	"testing"
)

func TestHash64(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testfn(t, hash64Generic) })
}

func BenchmarkHash64(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchfn(b, hash64Generic) })
}

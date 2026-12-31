package highway

import "testing"

func TestHash64(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testfn64(t, hash64Generic) })
}

func TestHash128(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testfn128(t, hash128Generic) })
}

func TestHash256(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testfn256(t, hash256Generic) })
}

func BenchmarkHash64(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchfn64(b, hash64Generic) })
}

func BenchmarkHash128(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchfn128(b, hash128Generic) })
}

func BenchmarkHash256(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchfn256(b, hash256Generic) })
}

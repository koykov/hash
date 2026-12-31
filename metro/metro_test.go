package metro

import "testing"

func TestHash64(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testfn64(t, hash64Generic) })
}

func TestHash128(t *testing.T) {
	t.Run("generic", func(t *testing.T) {
		testfn128(t, func(data []byte, seed uint64) (uint64, uint64) {
			h := hash128Generic(data, seed)
			return h[0], h[1]
		})
	})
}

func BenchmarkHash64(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchfn64(b, hash64Generic) })
}

func BenchmarkHash128(b *testing.B) {
	b.Run("generic", func(b *testing.B) {
		benchfn128(b, func(data []byte, seed uint64) (uint64, uint64) {
			h := hash128Generic(data, seed)
			return h[0], h[1]
		})
	})
}

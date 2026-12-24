package highway

import (
	"strconv"
	"testing"

	"golang.org/x/sys/cpu"
)

type stage struct {
	data    string
	key     Key
	hash64  uint64
	hash128 [2]uint64
	hash256 [4]uint64
}

type bstage struct {
	data []byte
}

var (
	stages = []stage{
		{
			data:    "foo",
			key:     Key{1, 2, 3, 4},
			hash64:  9859378340892451915,
			hash128: [2]uint64{11706677712814371206, 4410658883535296641},
			hash256: [4]uint64{11976519617788884014, 7931315462684698195, 16103404768441509400, 7280876034644783291},
		},
		{
			data:    "foobar",
			key:     Key{1, 2, 3, 4},
			hash64:  9918315496747124426,
			hash128: [2]uint64{11075638380637778854, 4473070949374928523},
			hash256: [4]uint64{5824518272286942966, 16861439246469016720, 13762183892873225750, 17763125831714132369},
		},
		{
			data:    "The quick brown fox jumps over the lazy dog",
			key:     Key{1, 2, 3, 4},
			hash64:  2834632039609883303,
			hash128: [2]uint64{1392881838727189294, 342905740284669911},
			hash256: [4]uint64{15237698151047879401, 3671790918387159650, 8435811979156640686, 15111839126228456129},
		},
		{
			data:    "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Pellentesque eget risus vitae est sagittis euismod. Integer id nibh ut ligula aliquam sagittis.",
			key:     Key{1, 2, 3, 4},
			hash64:  8213030592213311714,
			hash128: [2]uint64{15455821470471741311, 4834011644375232670},
			hash256: [4]uint64{10122432682956746660, 17119628479380443130, 17398149750842642152, 1551113674346516528},
		},
	}
	bstages  []bstage
	benchKey = Key{1, 2, 3, 4}
)

func init() {
	for _, size := range []int{0, 1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024, 65536, 131072, 524288, 1048576, 5242880} {
		b := make([]byte, size)
		for j := 0; j < len(b); j++ {
			b[j] = byte(j)
		}
		bstages = append(bstages, bstage{data: b})
	}
}

func TestHash64(t *testing.T) {
	testfn := func(t *testing.T, fn func([]byte, Key) uint64) {
		for i := 0; i < len(stages); i++ {
			stage := &stages[i]
			t.Run(strconv.Itoa(len(stage.data)), func(t *testing.T) {
				result := fn([]byte(stage.data), stage.key)
				if result != stage.hash64 {
					t.Errorf("Hash64(%s) = %d, want %d", stage.data, result, stage.hash64)
				}
			})
		}
	}
	t.Run("generic", func(t *testing.T) { testfn(t, hash64Generic) })
	if cpu.X86.HasSSE41 {
		t.Run("sse4", func(t *testing.T) { testfn(t, hash64SSE4) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfn(t, hash64AVX2) })
	}
}

func TestHash128(t *testing.T) {
	testfn := func(t *testing.T, fn func([]byte, Key) [2]uint64) {
		for i := 0; i < len(stages); i++ {
			stage := &stages[i]
			t.Run(strconv.Itoa(len(stage.data)), func(t *testing.T) {
				result := fn([]byte(stage.data), stage.key)
				if result != stage.hash128 {
					t.Errorf("Hash128(%s) = %v, want %v", stage.data, result, stage.hash128)
				}
			})
		}
	}
	t.Run("generic", func(t *testing.T) { testfn(t, hash128Generic) })
	if cpu.X86.HasSSE41 {
		t.Run("sse4", func(t *testing.T) { testfn(t, hash128SSE4) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfn(t, hash128AVX2) })
	}
}

func TestHash256(t *testing.T) {
	testfn := func(t *testing.T, fn func([]byte, Key) [4]uint64) {
		for i := 0; i < len(stages); i++ {
			stage := &stages[i]
			t.Run(strconv.Itoa(len(stage.data)), func(t *testing.T) {
				result := fn([]byte(stage.data), stage.key)
				if result != stage.hash256 {
					t.Errorf("Hash256(%s) = %v, want %v", stage.data, result, stage.hash256)
				}
			})
		}
	}
	t.Run("generic", func(t *testing.T) { testfn(t, hash256Generic) })
	if cpu.X86.HasSSE41 {
		t.Run("sse4", func(t *testing.T) { testfn(t, hash256SSE4) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfn(t, hash256AVX2) })
	}
}

func BenchmarkHash64(b *testing.B) {
	benchfn := func(b *testing.B, fn func([]byte, Key) uint64) {
		for i := 0; i < len(bstages); i++ {
			st := bstages[i]
			b.Run(strconv.Itoa(len(st.data)), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(st.data)))
				for j := 0; j < b.N; j++ {
					fn(st.data, benchKey)
				}
			})
		}
	}
	b.Run("generic", func(b *testing.B) { benchfn(b, hash64Generic) })
	if cpu.X86.HasSSE41 {
		b.Run("sse4", func(b *testing.B) { benchfn(b, hash64SSE4) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfn(b, hash64AVX2) })
	}
}

func BenchmarkHash128(b *testing.B) {
	benchfn := func(b *testing.B, fn func([]byte, Key) [2]uint64) {
		for i := 0; i < len(bstages); i++ {
			st := bstages[i]
			b.Run(strconv.Itoa(len(st.data)), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(st.data)))
				for j := 0; j < b.N; j++ {
					fn(st.data, benchKey)
				}
			})
		}
	}
	b.Run("generic", func(b *testing.B) { benchfn(b, hash128Generic) })
	if cpu.X86.HasSSE41 {
		b.Run("sse4", func(b *testing.B) { benchfn(b, hash128SSE4) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfn(b, hash128AVX2) })
	}
}

func BenchmarkHash256(b *testing.B) {
	benchfn := func(b *testing.B, fn func([]byte, Key) [4]uint64) {
		for i := 0; i < len(bstages); i++ {
			st := bstages[i]
			b.Run(strconv.Itoa(len(st.data)), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(st.data)))
				for j := 0; j < b.N; j++ {
					fn(st.data, benchKey)
				}
			})
		}
	}
	b.Run("generic", func(b *testing.B) { benchfn(b, hash256Generic) })
	if cpu.X86.HasSSE41 {
		b.Run("sse4", func(b *testing.B) { benchfn(b, hash256SSE4) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfn(b, hash256AVX2) })
	}
}

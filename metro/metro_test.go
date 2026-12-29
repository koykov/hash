package metro

import (
	"strconv"
	"testing"
)

type stage struct {
	data    string
	seed    uint64
	hash64  uint64
	hash128 [2]uint64
}

type bstage struct {
	data []byte
}

var (
	stages = []stage{
		{
			data:    "foo",
			seed:    0x12345678,
			hash64:  2380772528196146020,
			hash128: [2]uint64{17949631740792705275, 8991474027653484836},
		},
		{
			data:    "foobar",
			seed:    0x12345678,
			hash64:  5426739015579503264,
			hash128: [2]uint64{3972895474774536955, 18246469663299570930},
		},
		{
			data:    "The quick brown fox jumps over the lazy dog",
			seed:    0x12345678,
			hash64:  3210435738747958464,
			hash128: [2]uint64{10519808379090762444, 395168348050836046},
		},
		{
			data:    "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Pellentesque eget risus vitae est sagittis euismod. Integer id nibh ut ligula aliquam sagittis.",
			seed:    0x12345678,
			hash64:  13537174898478009123,
			hash128: [2]uint64{6001879636519351909, 15368227032245481045},
		},
	}
	bstages   []bstage
	benchSeed = uint64(0x12345678)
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
	testfn := func(t *testing.T, fn func([]byte, uint64) uint64) {
		for i := 0; i < len(stages); i++ {
			stage := &stages[i]
			t.Run(strconv.Itoa(len(stage.data)), func(t *testing.T) {
				result := fn([]byte(stage.data), stage.seed)
				if result != stage.hash64 {
					t.Errorf("Hash64(%s) = %d, want %d", stage.data, result, stage.hash64)
				}
			})
		}
	}
	t.Run("generic", func(t *testing.T) { testfn(t, hash64Generic) })
	testHash64Arch(t, testfn)
}

func TestHash128(t *testing.T) {
	testfn := func(t *testing.T, fn func([]byte, uint64) (uint64, uint64)) {
		for i := 0; i < len(stages); i++ {
			stage := &stages[i]
			t.Run(strconv.Itoa(len(stage.data)), func(t *testing.T) {
				h0, h1 := fn([]byte(stage.data), stage.seed)
				if result := [2]uint64{h0, h1}; result != stage.hash128 {
					t.Errorf("Hash128(%s) = %v, want %v", stage.data, result, stage.hash128)
				}
			})
		}
	}
	t.Run("generic", func(t *testing.T) {
		testfn(t, func(data []byte, seed uint64) (uint64, uint64) {
			h := hash128Generic(data, seed)
			return h[0], h[1]
		})
	})
	testHash128Arch(t, testfn)
}

func BenchmarkHash64(b *testing.B) {
	benchfn := func(b *testing.B, fn func([]byte, uint64) uint64) {
		for i := 0; i < len(bstages); i++ {
			st := bstages[i]
			b.Run(strconv.Itoa(len(st.data)), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(st.data)))
				for j := 0; j < b.N; j++ {
					fn(st.data, benchSeed)
				}
			})
		}
	}
	b.Run("generic", func(b *testing.B) { benchfn(b, hash64Generic) })
	benchHash64Arch(b, benchfn)
}

func BenchmarkHash128(b *testing.B) {
	benchfn := func(b *testing.B, fn func([]byte, uint64) (uint64, uint64)) {
		for i := 0; i < len(bstages); i++ {
			st := bstages[i]
			b.Run(strconv.Itoa(len(st.data)), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(st.data)))
				for j := 0; j < b.N; j++ {
					fn(st.data, benchSeed)
				}
			})
		}
	}
	b.Run("generic", func(b *testing.B) {
		benchfn(b, func(data []byte, seed uint64) (uint64, uint64) {
			h := hash128Generic(data, seed)
			return h[0], h[1]
		})
	})
	benchHash128Arch(b, benchfn)
}

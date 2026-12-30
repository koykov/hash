package highway

import (
	"strconv"
	"testing"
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

type hash64Impl struct {
	name string
	fn   func([]byte, Key) uint64
}

type hash128Impl struct {
	name string
	fn   func([]byte, Key) [2]uint64
}

type hash256Impl struct {
	name string
	fn   func([]byte, Key) [4]uint64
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
	bstages     []bstage
	benchKey    = Key{1, 2, 3, 4}
	hash64Impls = []hash64Impl{
		{name: "generic", fn: hash64Generic},
	}
	hash128Impls = []hash128Impl{
		{name: "generic", fn: hash128Generic},
	}
	hash256Impls = []hash256Impl{
		{name: "generic", fn: hash256Generic},
	}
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
	for i := 0; i < len(hash64Impls); i++ {
		impl := hash64Impls[i]
		t.Run(impl.name, func(t *testing.T) { testfn(t, impl.fn) })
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
	for i := 0; i < len(hash128Impls); i++ {
		impl := hash128Impls[i]
		t.Run(impl.name, func(t *testing.T) { testfn(t, impl.fn) })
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
	for i := 0; i < len(hash256Impls); i++ {
		impl := hash256Impls[i]
		t.Run(impl.name, func(t *testing.T) { testfn(t, impl.fn) })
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
	for i := 0; i < len(hash64Impls); i++ {
		impl := hash64Impls[i]
		b.Run(impl.name, func(b *testing.B) { benchfn(b, impl.fn) })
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
	for i := 0; i < len(hash128Impls); i++ {
		impl := hash128Impls[i]
		b.Run(impl.name, func(b *testing.B) { benchfn(b, impl.fn) })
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
	for i := 0; i < len(hash256Impls); i++ {
		impl := hash256Impls[i]
		b.Run(impl.name, func(b *testing.B) { benchfn(b, impl.fn) })
	}
}

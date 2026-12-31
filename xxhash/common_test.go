package xxhash

import (
	"strconv"
	"strings"
	"testing"
)

type stage struct {
	data   string
	hash64 uint64
}

type bstage struct {
	data []byte
}

var (
	stages = []stage{
		{
			data:   "foo",
			hash64: 3728699739546630719,
		},
		{
			data:   "foobar",
			hash64: 11721187498075204345,
		},
		{
			data:   "The quick brown fox jumps over the lazy dog",
			hash64: 802816344064684476,
		},
		{
			data:   "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Pellentesque eget risus vitae est sagittis euismod. Integer id nibh ut ligula aliquam sagittis.",
			hash64: 7536621141780310046,
		},
		{
			data:   strings.Repeat("The quick brown fox jumps over the lazy dog. ", 7),
			hash64: 10385077507546507268,
		},
		{
			data:   strings.Repeat("0123456789abcdef", 37),
			hash64: 1984850733992482630,
		},
		{
			data:   strings.Repeat("0123456789abcdef", 256),
			hash64: 9346184569909911028,
		},
	}
	bstages []bstage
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

func testfn(t *testing.T, fn func([]byte) uint64) {
	for i := 0; i < len(stages); i++ {
		stage := &stages[i]
		t.Run(strconv.Itoa(len(stage.data)), func(t *testing.T) {
			result := fn([]byte(stage.data))
			if result != stage.hash64 {
				t.Errorf("Hash64(%s) = %d, want %d", stage.data, result, stage.hash64)
			}
		})
	}
}

func benchfn(b *testing.B, fn func([]byte) uint64) {
	for i := 0; i < len(bstages); i++ {
		st := bstages[i]
		b.Run(strconv.Itoa(len(st.data)), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(st.data)))
			for j := 0; j < b.N; j++ {
				fn(st.data)
			}
		})
	}
}

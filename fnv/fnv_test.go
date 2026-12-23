package fnv

import (
	"hash/fnv"
	"testing"
)

var stages = []struct {
	data    string
	hash32  uint32
	hash32a uint32
	hash64  uint64
	hash64a uint64
}{
	{
		data:    "",
		hash32:  2166136261,
		hash32a: 2166136261,
		hash64:  14695981039346656037,
		hash64a: 14695981039346656037,
	},
	{
		data:    "foo",
		hash32:  1083137555,
		hash32a: 2851307223,
		hash64:  15621798640163566899,
		hash64a: 15902901984413996407,
	},
	{
		data:    "foobar",
		hash32:  837857890,
		hash32a: 3214735720,
		hash64:  3750802935296928194,
		hash64a: 9625390261332436968,
	},
	{
		data:    "The quick brown fox jumps over the lazy dog",
		hash32:  3922226286,
		hash32a: 76545936,
		hash64:  12156045600678443726,
		hash64a: 17580284887202820368,
	},
	{
		data:    "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Pellentesque eget risus vitae est sagittis euismod. Integer id nibh ut ligula aliquam sagittis.",
		hash32:  3292857305,
		hash32a: 1188270929,
		hash64:  15615971020568113913,
		hash64a: 8713077696443677873,
	},
}

func TestHash32(t *testing.T) {
	for i := 0; i < len(stages); i++ {
		stage := &stages[i]
		t.Run("", func(t *testing.T) {
			result := Hash32([]byte(stage.data))
			if result != stage.hash32 {
				t.Errorf("Hash32(%s) = %d, want %d", stage.data, result, stage.hash32)
			}
		})
	}
}

func TestHash32a(t *testing.T) {
	for i := 0; i < len(stages); i++ {
		stage := &stages[i]
		t.Run("", func(t *testing.T) {
			result := Hash32a([]byte(stage.data))
			if result != stage.hash32a {
				t.Errorf("Hash32a(%s) = %d, want %d", stage.data, result, stage.hash32a)
			}
		})
	}
}

func TestHash64(t *testing.T) {
	for i := 0; i < len(stages); i++ {
		stage := &stages[i]
		t.Run("", func(t *testing.T) {
			result := Hash64([]byte(stage.data))
			if result != stage.hash64 {
				t.Errorf("Hash64(%s) = %d, want %d", stage.data, result, stage.hash64)
			}
		})
	}
}

func TestHash64a(t *testing.T) {
	for i := 0; i < len(stages); i++ {
		stage := &stages[i]
		t.Run("", func(t *testing.T) {
			result := Hash64a([]byte(stage.data))
			if result != stage.hash64a {
				t.Errorf("Hash64a(%s) = %d, want %d", stage.data, result, stage.hash64a)
			}
		})
	}
}

func BenchmarkFnv32(b *testing.B) {
	p := s2b("foobar")
	r := uint32(0x31f0b262)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		h := Hash32(p)
		if h != r {
			b.Error(h, "not equal to", r)
		}
	}
}

func BenchmarkFnv32Native(b *testing.B) {
	p := s2b("foobar")
	r := uint32(0x31f0b262)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		f := fnv.New32()
		_, _ = f.Write(p)
		h := f.Sum32()
		if h != r {
			b.Error(h, "not equal to", r)
		}
	}
}

func BenchmarkFnv32a(b *testing.B) {
	p := s2b("foobar")
	r := uint32(0xbf9cf968)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		h := Hash32a(p)
		if h != r {
			b.Error(h, "not equal to", r)
		}
	}
}

func BenchmarkFnv32aNative(b *testing.B) {
	p := s2b("foobar")
	r := uint32(0xbf9cf968)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		f := fnv.New32a()
		_, _ = f.Write(p)
		h := f.Sum32()
		if h != r {
			b.Error(h, "not equal to", r)
		}
	}
}

func BenchmarkFnv64(b *testing.B) {
	p := s2b("foobar")
	r := uint64(0x340d8765a4dda9c2)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		h := Hash64(p)
		if h != r {
			b.Error(h, "not equal to", r)
		}
	}
}

func BenchmarkFnv64Native(b *testing.B) {
	p := s2b("foobar")
	r := uint64(0x340d8765a4dda9c2)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		f := fnv.New64()
		_, _ = f.Write(p)
		h := f.Sum64()
		if h != r {
			b.Error(h, "not equal to", r)
		}
	}
}

func BenchmarkFnv64a(b *testing.B) {
	p := s2b("foobar")
	r := uint64(0x85944171f73967e8)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		h := Hash64a(p)
		if h != r {
			b.Error(h, "not equal to", r)
		}
	}
}

func BenchmarkFnv64aNative(b *testing.B) {
	p := s2b("foobar")
	r := uint64(0x85944171f73967e8)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		f := fnv.New64a()
		_, _ = f.Write(p)
		h := f.Sum64()
		if h != r {
			b.Error(h, "not equal to", r)
		}
	}
}

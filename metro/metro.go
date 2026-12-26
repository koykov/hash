package metro

import (
	"math/bits"
	"unsafe"
)

type byteseq interface {
	~[]byte | ~string
}

const (
	k64v0 = 0xD6D018F5
	k64v1 = 0xA2AA033B
	k64v2 = 0x62992FC1
	k64v3 = 0x30BC5B29

	k128v0 = 0xC83A91E1
	k128v1 = 0x8648DBDB
	k128v2 = 0x7BDEC03B
	k128v3 = 0x2F5870A5
)

func Hash64[T byteseq](p T, seed uint64) uint64 {
	data := q2b(p)
	if len(data) >= 32 {
		return hash64(data, seed)
	}
	h := (seed + k64v2) * k64v0
	if len(data) >= 16 {
		v0 := h + (leu64(data[:8]) * k64v2)
		v0 = bits.RotateLeft64(v0, -29) * k64v3
		v1 := h + (leu64(data[8:16]) * k64v2)
		v1 = bits.RotateLeft64(v1, -29) * k64v3
		v0 ^= bits.RotateLeft64(v0*k64v0, -21) + v1
		v1 ^= bits.RotateLeft64(v1*k64v3, -21) + v0
		h += v1
		data = data[16:]
	}
	if len(data) >= 8 {
		h += leu64(data[:8]) * k64v3
		h ^= bits.RotateLeft64(h, -55) * k64v1
		data = data[8:]
	}
	if len(data) >= 4 {
		h += leu32(data[:4]) * k64v3
		h ^= bits.RotateLeft64(h, -26) * k64v1
		data = data[4:]
	}
	if len(data) >= 2 {
		h += leu16(data[:2]) * k64v3
		data = data[2:]
		h ^= bits.RotateLeft64(h, -48) * k64v1
	}
	if len(data) >= 1 {
		h += uint64(data[0]) * k64v3
		h ^= bits.RotateLeft64(h, -37) * k64v1
	}
	h ^= bits.RotateLeft64(h, -28)
	h *= k64v0
	h ^= bits.RotateLeft64(h, -29)
	return h
}

func Hash128[T byteseq](p T, seed uint64) [2]uint64 {
	return hash128(q2b(p), seed)
}

func q2b[T byteseq](p T) []byte {
	if unsafe.Sizeof(p) == unsafe.Sizeof([]byte(nil)) {
		return *(*[]byte)(unsafe.Pointer(&p))
	}
	type header struct {
		ptr uintptr
		len int
	}
	type bheader struct {
		ptr uintptr
		len int
		cap int
	}
	h := *(*header)(unsafe.Pointer(&p))
	bh := bheader{
		ptr: h.ptr,
		len: h.len,
		cap: h.len,
	}
	return *(*[]byte)(unsafe.Pointer(&bh))
}

func hash64Generic(p []byte, seed uint64) (h uint64) {
	h = (seed + k64v2) * k64v0
	if len(p) >= 32 {
		v0, v1, v2, v3 := h, h, h, h
		p = p[:len(p):len(p)]

		i := 0
		for ; i <= len(p)-32; i += 32 {
			b := p[i : i+32]
			v0 += leu64(b[:8]) * k64v0
			v0 = bits.RotateLeft64(v0, -29) + v2
			v1 += leu64(b[8:16]) * k64v1
			v1 = bits.RotateLeft64(v1, -29) + v3
			v2 += leu64(b[16:24]) * k64v2
			v2 = bits.RotateLeft64(v2, -29) + v0
			v3 += leu64(b[24:32]) * k64v3
			v3 = bits.RotateLeft64(v3, -29) + v1
		}
		p = p[i:]

		v2 ^= bits.RotateLeft64(((v0+v3)*k64v0)+v1, -37) * k64v1
		v3 ^= bits.RotateLeft64(((v1+v2)*k64v1)+v0, -37) * k64v0
		v0 ^= bits.RotateLeft64(((v0+v2)*k64v0)+v3, -37) * k64v1
		v1 ^= bits.RotateLeft64(((v1+v3)*k64v1)+v2, -37) * k64v0
		h += v0 ^ v1
	}
	if len(p) >= 16 {
		v0 := h + (leu64(p[:8]) * k64v2)
		v0 = bits.RotateLeft64(v0, -29) * k64v3
		v1 := h + (leu64(p[8:16]) * k64v2)
		v1 = bits.RotateLeft64(v1, -29) * k64v3
		v0 ^= bits.RotateLeft64(v0*k64v0, -21) + v1
		v1 ^= bits.RotateLeft64(v1*k64v3, -21) + v0
		h += v1
		p = p[16:]
	}
	if len(p) >= 8 {
		h += leu64(p[:8]) * k64v3
		p = p[8:]
		h ^= bits.RotateLeft64(h, -55) * k64v1
	}
	if len(p) >= 4 {
		h += uint64(leu32(p[:4])) * k64v3
		h ^= bits.RotateLeft64(h, -26) * k64v1
		p = p[4:]
	}
	if len(p) >= 2 {
		h += uint64(leu16(p[:2])) * k64v3
		p = p[2:]
		h ^= bits.RotateLeft64(h, -48) * k64v1
	}
	if len(p) >= 1 {
		h += uint64(p[0]) * k64v3
		h ^= bits.RotateLeft64(h, -37) * k64v1
	}

	h ^= bits.RotateLeft64(h, -28)
	h *= k64v0
	h ^= bits.RotateLeft64(h, -29)

	return
}

func hash128Generic(p []byte, seed uint64) [2]uint64 {
	h0, h1 := (seed-k128v0)*k128v3, (seed+k128v1)*k128v2
	var v0, v1 uint64
	if len(p) >= 32 {
		v0, v1 = (seed+k128v0)*k128v2, (seed-k128v1)*k128v3
		p = p[:len(p):len(p)]

		i := 0
		for ; i <= len(p)-32; i += 32 {
			b := p[i : i+32]
			h0 += leu64(b[:8]) * k128v0
			h0 = rotr(h0, 29) + v0
			h1 += leu64(b[8:16]) * k128v1
			h1 = rotr(h1, 29) + v1
			v0 += leu64(b[16:24]) * k128v2
			v0 = rotr(v0, 29) + h0
			v1 += leu64(b[24:32]) * k128v3
			v1 = rotr(v1, 29) + h1
		}
		p = p[i:]

		v0 ^= rotr(((h0+v1)*k128v0)+h1, 21) * k128v1
		v1 ^= rotr(((h1+v0)*k128v1)+h0, 21) * k128v0
		h0 ^= rotr(((h0+v0)*k128v0)+v1, 21) * k128v1
		h1 ^= rotr(((h1+v1)*k128v1)+v0, 21) * k128v0
	}
	if len(p) >= 16 {
		h0 += leu64(p[:8]) * k128v2
		h0 = rotr(h0, 33) * k128v3
		h1 += leu64(p[8:16]) * k128v2
		h1 = rotr(h1, 33) * k128v3
		p = p[16:]
		h0 ^= rotr((h0*k128v2)+h1, 45) * k128v1
		h1 ^= rotr((h1*k128v3)+h0, 45) * k128v0
	}
	if len(p) >= 8 {
		h0 += leu64(p) * k128v2
		p = p[8:]
		h0 = rotr(h0, 33) * k128v3
		h0 ^= rotr((h0*k128v2)+h1, 27) * k128v1
	}
	if len(p) >= 4 {
		h1 += uint64(leu32(p)) * k128v2
		p = p[4:]
		h1 = rotr(h1, 33) * k128v3
		h1 ^= rotr((h1*k128v3)+h0, 46) * k128v0
	}
	if len(p) >= 2 {
		h0 += uint64(leu16(p)) * k128v2
		p = p[2:]
		h0 = rotr(h0, 33) * k128v3
		h0 ^= rotr((h0*k128v2)+h1, 22) * k128v1
	}
	if len(p) >= 1 {
		h1 += uint64(p[0]) * k128v2
		h1 = rotr(h1, 33) * k128v3
		h1 ^= rotr((h1*k128v3)+h0, 58) * k128v0
	}
	h0 += rotr((h0*k128v0)+h1, 13)
	h1 += rotr((h1*k128v1)+h0, 37)
	h0 += rotr((h0*k128v2)+h1, 13)
	h1 += rotr((h1*k128v3)+h0, 37)

	return [2]uint64{h0, h1}
}

func rotr(v uint64, k uint) uint64 {
	return (v >> k) | (v << (64 - k))
}

func leu16[T byteseq](b T) uint64 {
	_ = b[1]
	return uint64(b[0]) | uint64(b[1])<<8
}

func leu32[T byteseq](b T) uint64 {
	_ = b[3]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24
}

func leu64[T byteseq](b T) uint64 {
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

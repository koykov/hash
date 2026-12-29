package murmur

type byteseq interface {
	~[]byte | ~string
}

const (
	prime   = 0x5bd1e995
	prime64 = 0xc6a4a7935bd1e995
)

func Hash[T byteseq](p T, seed uint32) uint32 {
	n := len(p)
	ul := uint32(n)
	h := seed ^ ul
	off := 0
	for ; off <= n-4; off += 4 {
		k := leu32(p[off : off+4])
		k *= prime
		k ^= k >> 24
		k *= prime
		h *= prime
		h ^= k
	}

	switch n - off {
	case 3:
		h ^= uint32(p[off+2]) << 16
		fallthrough
	case 2:
		h ^= uint32(p[off+1]) << 8
		fallthrough
	case 1:
		h ^= uint32(p[off])
		h *= prime
	}

	h ^= h >> 13
	h *= prime
	h ^= h >> 15

	return h
}

func Hash64A[T byteseq](p T, seed uint64) uint64 {
	const r = 47

	n := len(p)
	ul := uint64(n)
	h := seed ^ ul*prime64
	off := 0
	for ; off <= n-8; off += 8 {
		k := leu64(p[off : off+8])
		k *= prime64
		k ^= k >> r
		k *= prime64
		h ^= k
		h *= prime64
	}

	switch n - off {
	case 7:
		h ^= uint64(p[off+6]) << 48
		fallthrough
	case 6:
		h ^= uint64(p[off+5]) << 40
		fallthrough
	case 5:
		h ^= uint64(p[off+4]) << 32
		fallthrough
	case 4:
		h ^= uint64(p[off+3]) << 24
		fallthrough
	case 3:
		h ^= uint64(p[off+2]) << 16
		fallthrough
	case 2:
		h ^= uint64(p[off+1]) << 8
		fallthrough
	case 1:
		h ^= uint64(p[off])
		h *= prime64
	}

	h ^= h >> r
	h *= prime64
	h ^= h >> r

	return h
}

func Hash64B[T byteseq](p T, seed uint64) uint64 {
	const r = 24

	n := len(p)
	ul := uint64(n)
	h1, h2 := uint32(seed)^uint32(ul), uint32(0)
	off := 0
	for ; off <= n-8; off += 8 {
		b := p[off : off+8]
		k1 := leu32(b[0:4])
		k1 *= prime
		k1 ^= k1 >> r
		k1 *= prime
		h1 *= prime
		h1 ^= k1

		k2 := leu32(b[4:8])
		k2 *= prime
		k2 ^= k2 >> r
		k2 *= prime
		h2 *= prime
		h2 ^= k2
	}

	if off <= n-4 {
		k1 := leu32(p[off : off+4])
		k1 *= prime
		k1 ^= k1 >> r
		k1 *= prime
		h1 *= prime
		h1 ^= k1
		off += 4
	}

	switch n - off {
	case 3:
		h2 ^= uint32(p[off+2]) << 16
		fallthrough
	case 2:
		h2 ^= uint32(p[off+1]) << 8
		fallthrough
	case 1:
		h2 ^= uint32(p[off])
		h2 *= prime
	}

	h1 ^= h2 >> 18
	h1 *= prime
	h2 ^= h1 >> 22
	h2 *= prime
	h1 ^= h2 >> 17
	h1 *= prime
	h2 ^= h1 >> 19
	h2 *= prime

	h := uint64(h1)
	h = (h << 32) | uint64(h2)

	return h
}

func Hash2A[T byteseq](p T, seed uint32) uint32 {
	const r = 24

	n := len(p)
	h := seed
	off := 0
	for ; off <= n-4; off += 4 {
		k := leu32(p[off : off+4])
		k *= prime
		k ^= k >> r
		k *= prime
		h *= prime
		h ^= k
	}

	var t uint32
	switch n - off {
	case 3:
		t ^= uint32(p[off+2]) << 16
		fallthrough
	case 2:
		t ^= uint32(p[off+1]) << 8
		fallthrough
	case 1:
		t ^= uint32(p[off])
	}

	t *= prime
	t ^= t >> r
	t *= prime
	h *= prime
	h ^= t
	ll := uint32(n-off) * prime
	ll ^= ll >> r
	ll *= prime
	h *= prime
	h ^= ll

	h ^= h >> 13
	h *= prime
	h ^= h >> 15

	return h
}

func HashNeutral2[T byteseq](p T, seed uint32) uint32 {
	n := len(p)
	ul := uint32(n)
	h := seed ^ ul
	off := 0
	for ; off <= n-4; off += 4 {
		k := leu32(p[off : off+4])
		k *= prime
		k ^= k >> 24
		k *= prime
		h *= prime
		h ^= k
	}

	switch n - off {
	case 3:
		h ^= uint32(p[off+2]) << 16
		fallthrough
	case 2:
		h ^= uint32(p[off+1]) << 8
		fallthrough
	case 1:
		h ^= uint32(p[off])
		h *= prime
	}

	h ^= h >> 13
	h *= prime
	h ^= h >> 15

	return h
}

func HashAligned[T byteseq](p T, seed uint32) uint32 {
	const r = 24

	n := len(p)
	ul := uint32(n)
	h := seed ^ ul
	var align uint64
	if n > 0 {
		align = uint64(p[0] & 3)
	}
	off := 0
	if align != 0 && n >= 4 {
		var t, d uint32
		if align == 1 {
			t = uint32(p[2])<<16 | uint32(p[1])<<8 | uint32(p[0])
		} else if align == 2 {
			t = uint32(p[1])<<8 | uint32(p[0])
		} else {
			t = uint32(p[0])
		}
		t <<= 8 * uint32(align)
		off = int(4 - align)
		sl, sr := 8*(4-align), 8*align
		for ; off <= n-4; off += 4 {
			d = leu32(p[off : off+4])
			t = (t >> uint32(sr)) | (d << uint32(sl))
			k := t
			k *= prime
			k ^= k >> r
			k *= prime
			h *= prime
			h ^= k
			t = d
		}

		rem := n - off
		if uint64(rem) >= align {
			d = 0
			if align >= 1 {
				d |= uint32(p[off])
				if align >= 2 {
					d |= uint32(p[off+1]) << 8
					if align >= 3 {
						d |= uint32(p[off+2]) << 16
					}
				}
			}
			k := (t >> uint32(sr)) | (d << uint32(sl))
			k *= prime
			k ^= k >> r
			k *= prime
			h *= prime
			h ^= k
			off += int(align)
			switch n - off {
			case 3:
				h ^= uint32(p[off+2]) << 16
				fallthrough
			case 2:
				h ^= uint32(p[off+1]) << 8
				fallthrough
			case 1:
				h ^= uint32(p[off])
				h *= prime
			}
		} else {
			d = 0
			switch n - off {
			case 3:
				d |= uint32(p[off+2]) << 16
				fallthrough
			case 2:
				d |= uint32(p[off+1]) << 8
				fallthrough
			case 1:
				d |= uint32(p[off])
				fallthrough
			case 0:
				h ^= (t >> uint32(sr)) | (d << uint32(sl))
				h *= prime
			}
		}

		h ^= h >> 13
		h *= prime
		h ^= h >> 15

		return h
	}

	for ; off <= n-4; off += 4 {
		k := leu32(p[off : off+4])
		k *= prime
		k ^= k >> r
		k *= prime
		h *= prime
		h ^= k
	}

	switch n - off {
	case 3:
		h ^= uint32(p[off+2]) << 16
		fallthrough
	case 2:
		h ^= uint32(p[off+1]) << 8
		fallthrough
	case 1:
		h ^= uint32(p[off])
		h *= prime
	}

	h ^= h >> 13
	h *= prime
	h ^= h >> 15

	return h
}

func leu32[T byteseq](b T) uint32 {
	_ = b[3]
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

func leu64[T byteseq](b T) uint64 {
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

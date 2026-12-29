package murmur

type byteseq interface {
	~[]byte | ~string
}

const prime = 0xc6a4a793

func Hash[T byteseq](p T, seed uint32) uint32 {
	n := len(p)
	ul := uint32(n)
	h := seed ^ ul*prime
	off := 0
	for ; off <= n-4; off += 4 {
		k := leu32(p[off : off+4])
		h += k
		h *= prime
		h ^= h >> 16
	}

	switch n - off {
	case 3:
		h += uint32(p[off+2]) << 16
		fallthrough
	case 2:
		h += uint32(p[off+1]) << 8
		fallthrough
	case 1:
		h += uint32(p[off])
		h *= prime
		h ^= h >> 16
	}

	h *= prime
	h ^= h >> 10
	h *= prime
	h ^= h >> 17

	return h
}

func HashAligned[T byteseq](p T, seed uint32) uint32 {
	n := len(p)
	ul := uint32(n)
	h := seed ^ (ul * prime)
	var a uint64
	if n > 0 {
		a = uint64(p[0] & 3)
	}
	off := 0
	if a > 0 && n >= 4 {
		var t, d uint32
		if a == 1 {
			t = uint32(p[2])<<16 | uint32(p[1])<<8 | uint32(p[0])
		} else if a == 2 {
			t = uint32(p[1])<<8 | uint32(p[0])
		} else {
			t = uint32(p[0])
		}
		t <<= uint32(a) * 8
		off = 4 - int(a&3)
		sl, sr := 8*(4-a), 8*a
		for ; off <= n-4; off += 4 {
			d = leu32(p[off : off+4])
			t = (t >> uint32(sr)) | (d << uint32(sl))
			h += t
			h *= prime
			h ^= h >> 16
			t = d
		}

		rem := n - off
		pack := a
		if uint64(rem) < a {
			pack = uint64(rem)
		}
		d = 0
		if pack >= 1 {
			d |= uint32(p[off])
			if pack >= 2 {
				d |= uint32(p[off+1]) << 8
				if pack >= 3 {
					d |= uint32(p[off+2]) << 16
				}
			}
		}
		h += (t >> uint32(sr)) | (d << uint32(sl))
		h *= prime
		h ^= h >> 16
		off += int(pack)
	} else {
		for ; off <= n-4; off += 4 {
			h += leu32(p[off : off+4])
			h *= prime
			h ^= h >> 16
		}
	}

	switch n - off {
	case 3:
		h += uint32(p[off+2]) << 16
		fallthrough
	case 2:
		h += uint32(p[off+1]) << 8
		fallthrough
	case 1:
		h += uint32(p[off])
		h *= prime
		h ^= h >> 16
	}

	h *= prime
	h ^= h >> 10
	h *= prime
	h ^= h >> 17

	return h
}

func leu32[T byteseq](b T) uint32 {
	_ = b[3]
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

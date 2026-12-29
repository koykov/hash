package murmur

type byteseq interface {
	~[]byte | ~string
}

// Hash implement default Murmur v3 (x86/32) hash algorithm.
func Hash[T byteseq](p T, seed uint32) uint32 {
	const (
		c1 = 0xcc9e2d51
		c2 = 0x1b873593
		c3 = 0xe6546b64
	)

	ul := uint32(len(p))

	var h1 = seed
	var k1 uint32
	off := 0
	for ; off <= len(p)-4; off += 4 {
		k1 = leu32(p[off : off+4])

		k1 *= c1
		k1 = rotl(k1, 15)
		k1 *= c2

		h1 ^= k1
		h1 = rotl(h1, 13)
		h1 = h1*5 + c3
	}

	k1 = 0
	tail := p[off:]
	n := len(tail)
	if n >= 1 {
		k1 = uint32(tail[0])
		if n >= 2 {
			k1 ^= uint32(tail[1]) << 8
			if n >= 3 {
				k1 ^= uint32(tail[2]) << 16
			}
		}
		k1 *= c1
		k1 = rotl(k1, 15)
		k1 *= c2
		h1 ^= k1
	}

	return Fmix32(h1 ^ ul)
}

func Hash128x86[T byteseq](p T, seed uint32) [4]uint32 {
	const (
		c1 = 0x239b961b
		c2 = 0xab0e9789
		c3 = 0x38b34ae5
		c4 = 0xa1e38b93
	)

	ul := uint64(len(p))
	h0, h1, h2, h3 := seed, seed, seed, seed
	var k1, k2, k3, k4 uint32
	off := 0
	for ; off <= len(p)-16; off += 16 {
		b := p[off : off+16]
		k1, k2, k3, k4 = leu32(b[0:4]), leu32(b[4:8]), leu32(b[8:12]), leu32(b[12:16])

		k1 *= c1
		k1 = rotl(k1, 15)
		k1 *= c2
		h0 ^= k1
		h0 = rotl(h0, 19)
		h0 += h1
		h0 = h0*5 + 0x561ccd1b
		k2 *= c2
		k2 = rotl(k2, 16)
		k2 *= c3
		h1 ^= k2
		h1 = rotl(h1, 17)
		h1 += h2
		h1 = h1*5 + 0x0bcaa747
		k3 *= c3
		k3 = rotl(k3, 17)
		k3 *= c4
		h2 ^= k3
		h2 = rotl(h2, 15)
		h2 += h3
		h2 = h2*5 + 0x96cd1c35
		k4 *= c4
		k4 = rotl(k4, 18)
		k4 *= c1
		h3 ^= k4
		h3 = rotl(h3, 13)
		h3 += h0
		h3 = h3*5 + 0x32ac3b17
	}
	tail := p[off:]
	n := len(tail)

	k1, k2, k3, k4 = 0, 0, 0, 0
	if n >= 13 {
		k4 = uint32(tail[12])
		if n >= 14 {
			k4 |= uint32(tail[13]) << 8
			if n >= 15 {
				k4 |= uint32(tail[14]) << 16
			}
		}
		k4 *= c4
		k4 = rotl(k4, 18)
		k4 *= c1
		h3 ^= k4
	}
	if n >= 9 {
		k3 = uint32(tail[8])
		if n >= 10 {
			k3 |= uint32(tail[9]) << 8
			if n >= 11 {
				k3 |= uint32(tail[10]) << 16
				if n >= 12 {
					k3 |= uint32(tail[11]) << 24
				}
			}
		}
		k3 *= c3
		k3 = rotl(k3, 17)
		k3 *= c4
		h2 ^= k3
	}
	if n >= 5 {
		k2 = uint32(tail[4])
		if n >= 6 {
			k2 |= uint32(tail[5]) << 8
			if n >= 7 {
				k2 |= uint32(tail[6]) << 16
				if n >= 8 {
					k2 |= uint32(tail[7]) << 24
				}
			}
		}
		k2 *= c2
		k2 = rotl(k2, 16)
		k2 *= c3
		h1 ^= k2
	}
	if n >= 1 {
		k1 = uint32(tail[0])
		if n >= 2 {
			k1 |= uint32(tail[1]) << 8
			if n >= 3 {
				k1 |= uint32(tail[2]) << 16
				if n >= 4 {
					k1 |= uint32(tail[3]) << 24
				}
			}
		}
		k1 *= c1
		k1 = rotl(k1, 15)
		k1 *= c2
		h0 ^= k1
	}

	h0 ^= uint32(ul)
	h1 ^= uint32(ul)
	h2 ^= uint32(ul)
	h3 ^= uint32(ul)

	h0 += h1
	h0 += h2
	h0 += h3
	h1 += h0
	h2 += h0
	h3 += h0

	h0, h1, h2, h3 = Fmix32(h0), Fmix32(h1), Fmix32(h2), Fmix32(h3)

	h0 += h1
	h0 += h2
	h0 += h3
	h1 += h0
	h2 += h0
	h3 += h0

	return [4]uint32{h0, h1, h2, h3}
}

func Hash128x64[T byteseq](p T, seed uint64) [2]uint64 {
	const (
		c1 = 0x87c37b91114253d5
		c2 = 0x4cf5ad432745937f
	)

	ul := uint64(len(p))
	h0, h1 := seed, seed
	var k1, k2 uint64
	off := 0
	for ; off <= len(p)-16; off += 16 {
		b := p[off : off+16]
		k1, k2 = leu64(b[0:8]), leu64(b[8:16])

		k1 *= c1
		k1 = rotl64(k1, 31)
		k1 *= c2
		h0 ^= k1
		h0 = rotl64(h0, 27)
		h0 += h1
		h0 = h0*5 + 0x52dce729
		k2 *= c2
		k2 = rotl64(k2, 33)
		k2 *= c1
		h1 ^= k2
		h1 = rotl64(h1, 31)
		h1 += h0
		h1 = h1*5 + 0x38495ab5
	}
	tail := p[off:]
	n := len(tail)

	k1, k2 = 0, 0
	if n >= 9 {
		k2 = uint64(tail[8])
		if n >= 10 {
			k2 |= uint64(tail[9]) << 8
			if n >= 11 {
				k2 |= uint64(tail[10]) << 16
				if n >= 12 {
					k2 |= uint64(tail[11]) << 24
					if n >= 13 {
						k2 |= uint64(tail[12]) << 32
						if n >= 14 {
							k2 |= uint64(tail[13]) << 40
							if n >= 15 {
								k2 |= uint64(tail[14]) << 48
							}
						}
					}
				}
			}
		}
		k2 *= c2
		k2 = rotl64(k2, 33)
		k2 *= c1
		h1 ^= k2
	}
	if n >= 1 {
		k1 = uint64(tail[0])
		if n >= 2 {
			k1 |= uint64(tail[1]) << 8
			if n >= 3 {
				k1 |= uint64(tail[2]) << 16
				if n >= 4 {
					k1 |= uint64(tail[3]) << 24
					if n >= 5 {
						k1 |= uint64(tail[4]) << 32
						if n >= 6 {
							k1 |= uint64(tail[5]) << 40
							if n >= 7 {
								k1 |= uint64(tail[6]) << 48
								if n >= 8 {
									k1 |= uint64(tail[7]) << 56
								}
							}
						}
					}
				}
			}
		}
		k1 *= c1
		k1 = rotl64(k1, 31)
		k1 *= c2
		h0 ^= k1
	}

	h0 ^= ul
	h1 ^= ul

	h0 += h1
	h1 += h0

	h0, h1 = Fmix64(h0), Fmix64(h1)

	h0 += h1
	h1 += h0

	return [2]uint64{h0, h1}
}

func rotl(x uint32, r int8) (z uint32) {
	s := uint8(r) & (32 - 1)
	return (x << s) | (x >> (32 - s))
}

func rotl64(x uint64, r int8) (z uint64) {
	s := uint8(r) & (64 - 1)
	return (x << s) | (x >> (64 - s))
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

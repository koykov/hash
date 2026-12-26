package highway

import "unsafe"

const blocksz = 32

type byteseq interface {
	~[]byte | ~string
}

type Key [4]uint64

func Hash64[T byteseq](data T, key Key) uint64 {
	return hash64(q2b(data), key)
}

func Hash128[T byteseq](data T, key Key) [2]uint64 {
	return hash128(q2b(data), key)
}

func Hash256[T byteseq](data T, key Key) [4]uint64 {
	return hash256(q2b(data), key)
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

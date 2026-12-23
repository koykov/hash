package highway

type Hasher64[T byteseq] struct {
	Key Key
}

func (h Hasher64[T]) Sum64(p T) uint64 {
	return Hash64(p, h.Key)
}

type Hasher128x64[T byteseq] struct {
	Key Key
}

func (h Hasher128x64[T]) Sum128(p T) [2]uint64 {
	return Hash128(p, h.Key)
}

type Hasher256x64[T byteseq] struct {
	Key Key
}

func (h Hasher256x64[T]) Sum256(p T) [4]uint64 {
	return Hash256(p, h.Key)
}

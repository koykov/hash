//go:build amd64 && gc && !purego && !appengine

package xxhash

import "golang.org/x/sys/cpu"

var funcAMD64 func(data []byte) uint64

func init() {
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		funcAMD64 = hash64AVX512
		return
	}
	if cpu.X86.HasAVX2 {
		funcAMD64 = hash64AVX2
		return
	}
	funcAMD64 = hash64Generic
}

func hash64(data []byte) uint64 {
	return funcAMD64(data)
}

//go:noescape
func hash64AVX512(data []byte) uint64

//go:noescape
func hash64AVX2(data []byte) uint64

//go:build amd64 && gc && !purego && !appengine

package xxhash

import "golang.org/x/sys/cpu"

const (
	instrAVX2   = 1
	instrAVX512 = 2
)

var instr uint32

func init() {
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VL {
		instr = instrAVX512
		return
	}
	if cpu.X86.HasAVX2 {
		instr = instrAVX2
	}
}

//go:noescape
func Hash64Bytes(data []byte) uint64

//go:noescape
func hash64Small(data []byte) uint64

//go:noescape
func hash64AVX512(data []byte) uint64

//go:noescape
func hash64AVX2(data []byte) uint64

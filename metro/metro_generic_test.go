//go:build !amd64 || !gc || purego || appengine

package metro

import "testing"

func testHash64Arch(*testing.T, func(*testing.T, func([]byte, uint64) uint64)) {}

func testHash128Arch(*testing.T, func(*testing.T, func([]byte, uint64) (uint64, uint64))) {}

func benchHash64Arch(*testing.B, func(*testing.B, func([]byte, uint64) uint64)) {}

func benchHash128Arch(*testing.B, func(*testing.B, func([]byte, uint64) (uint64, uint64))) {}

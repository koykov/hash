//go:build !amd64 || !gc || purego || appengine

package highway

import "testing"

func testHash64Arch(*testing.T, func(*testing.T, func([]byte, Key) uint64)) {}

func testHash128Arch(*testing.T, func(*testing.T, func([]byte, Key) [2]uint64)) {}

func testHash256Arch(*testing.T, func(*testing.T, func([]byte, Key) [4]uint64)) {}

func benchHash64Arch(*testing.B, func(*testing.B, func([]byte, Key) uint64)) {}

func benchHash128Arch(*testing.B, func(*testing.B, func([]byte, Key) [2]uint64)) {}

func benchHash256Arch(*testing.B, func(*testing.B, func([]byte, Key) [4]uint64)) {}

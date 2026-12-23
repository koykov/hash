# Hash functions

Collection of fast and alloc-free non-cryptographic hash functions over `[]byte` and `string`.
Currently supported algorithms:
* [FNV](fnv) - legacy FNV-1 32/64-bit (deprecated, use FNV2 instead)
* [FNV2](fnv2) - generic FNV-1 and FNV-1a 32/64-bit ([reference](http://www.isthe.com/chongo/tech/comp/fnv/))
* [MurmurHash](murmur) - MurmurHash1/2/3 ([reference](https://github.com/aappleby/smhasher))
  * [v1](murmur/v1) - MurmurHash1 32-bit
  * [v2](murmur/v2) - MurmurHash2 32/64-bit (including 2A, Neutral2 and aligned variants)
  * [v3](murmur/v3) - MurmurHash3 x86/32, x86/128 and x64/128-bit
* [MetroHash](metro) - MetroHash 64/128-bit ([reference](https://github.com/jandrewrogers/MetroHash))
* [HighwayHash](highway) - HighwayHash 64/128/256-bit with 256-bit key ([reference](https://github.com/google/highwayhash))
* [xxHash](xxhash) - xxHash64 ([reference](https://github.com/Cyan4973/xxHash))

## Hashers

Every package provides `Hasher*` implementations of the generic interfaces defined in the root package:
`Hasher32`, `Hasher64`, `Hasher128x86`, `Hasher128x64`, `Hasher256x64`.
Hashers accept `Seed`/`Key` fields and implement the corresponding `Sum32`/`Sum64`/`Sum128`/`Sum256` methods:

```go
h := metro.Hasher64[string]{Seed: 42}
sum := h.Sum64("data")
```

Library also provides `WrapFunc32`/`WrapFunc64`/`WrapFunc128`/`WrapFunc256` adapters to build a hasher from a plain function.

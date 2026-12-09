package bloomfilter

import (
	"hash"
	"sync"

	"github.com/twmb/murmur3"
)

// BloomFilter supports concurrent Add, Test, and Clear calls. Do not copy it after use.
type BloomFilter struct {
	mu     sync.Mutex
	bitset []bool
	size   uint32
	k      uint32
	hashes []hash.Hash32
}

func New(size uint32, k uint32) *BloomFilter {
	if size == 0 || k == 0 {
		panic("bloomfilter: size and hash count must be positive")
	}
	bf := &BloomFilter{
		bitset: make([]bool, size),
		size:   size,
		k:      k,
		hashes: make([]hash.Hash32, k),
	}
	var i uint32
	for i = 0; i < k; i++ {
		bf.hashes[i] = murmur3.SeedNew32(i)
	}
	return bf
}

func (bf *BloomFilter) Add(val []byte) {
	bf.mu.Lock()
	defer bf.mu.Unlock()
	for _, h := range bf.hashes {
		h.Reset()
		_, _ = h.Write(val)
		idx := h.Sum32() % bf.size
		bf.bitset[idx] = true
	}
}

func (bf *BloomFilter) Test(val []byte) bool {
	bf.mu.Lock()
	defer bf.mu.Unlock()
	for _, h := range bf.hashes {
		h.Reset()
		_, _ = h.Write(val)
		idx := h.Sum32() % bf.size
		if !bf.bitset[idx] {
			return false
		}
	}
	return true
}

func (bf *BloomFilter) Clear() {
	bf.mu.Lock()
	defer bf.mu.Unlock()
	for i := range bf.bitset {
		bf.bitset[i] = false
	}
}

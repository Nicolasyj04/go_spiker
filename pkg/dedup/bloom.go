package dedup

import (
	"hash/fnv"
	"sync"
)

// BloomFilter 这是一个简化的布隆过滤器实现
type BloomFilter struct {
	bitmap []uint64   // 位数组
	m      uint       // 位数组的长度 (bits)
	k      uint       // 哈希函数的个数
	lock   sync.Mutex // 保证并发安全
}

// NewBloomFilter 创建布隆过滤器
// size: 预期数据量 (如 1000万)
func NewBloomFilter(size uint) *BloomFilter {
	// 为了降低误判率，位数组长度通常设为预期的 10-20 倍
	// 哈希函数个数通常设为 3-7 个
	m := size * 20
	k := uint(5)

	return &BloomFilter{
		// uint64 占 64 位，所以数组长度为 m/64 + 1
		bitmap: make([]uint64, m/64+1),
		m:      m,
		k:      k,
	}
}

// AddIfAbsent 尝试添加，如果已存在返回 false，否则添加并返回 true
func (b *BloomFilter) AddIfAbsent(key string) bool {
	b.lock.Lock()
	defer b.lock.Unlock()

	exists := true
	// 计算 k 个哈希值
	for i := uint(0); i < b.k; i++ {
		offset := b.hash(key, i)
		// 检查该位是否为 1
		// bitmap[offset/64] 定位到具体的 uint64 块
		// (1 << (offset % 64)) 生成一个只有该位为 1 的掩码
		if (b.bitmap[offset/64] & (1 << (offset % 64))) == 0 {
			exists = false
			// 如果这一位是 0，说明肯定没存过，将其置为 1
			b.bitmap[offset/64] |= (1 << (offset % 64))
		}
	}

	// 如果所有位之前都是 1 (exists=true)，说明可能重复，返回 false (不添加)
	// 只要有一位之前是 0 (exists=false)，说明是新数据，返回 true (已添加)
	return !exists
}

// hash 生成第 i 个哈希值
func (b *BloomFilter) hash(key string, i uint) uint {
	h := fnv.New64a()
	h.Write([]byte(key))
	h.Write([]byte{byte(i)}) // 简单的加盐，模拟多个哈希函数
	hashVal := h.Sum64()
	return uint(hashVal % uint64(b.m))
}

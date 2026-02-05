package dedup

// Deduplicator 定义了去重器的标准行为
type Deduplicator interface {
	// AddIfAbsent 如果 key 不存在，则添加并返回 true
	// 如果 key 已存在，则返回 false
	AddIfAbsent(key string) bool
}

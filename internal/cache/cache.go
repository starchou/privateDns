// Package cache LRU 缓存，含原子命中率统计
package cache

import (
	"sync/atomic"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/miekg/dns"
)

// Stats 缓存统计
type Stats struct {
	Hits   uint64  `json:"hits"`
	Misses uint64  `json:"misses"`
	Size   int     `json:"size"`
	HitRate float64 `json:"hit_rate"`
}

// Cache DNS 响应 LRU 缓存
type Cache struct {
	lru        *lru.Cache[string, *entry]
	defaultTTL time.Duration
	hits       atomic.Uint64
	misses     atomic.Uint64
}

type entry struct {
	msg       *dns.Msg
	expiresAt time.Time
}

// New 创建缓存，maxEntries 上限，defaultTTL 默认过期时间
func New(maxEntries int, defaultTTL time.Duration) *Cache {
	l, _ := lru.New[string, *entry](maxEntries)
	return &Cache{lru: l, defaultTTL: defaultTTL}
}

// Get 查缓存，未命中或过期返回 nil
func (c *Cache) Get(key string) *dns.Msg {
	e, ok := c.lru.Get(key)
	if !ok || time.Now().After(e.expiresAt) {
		if ok {
			c.lru.Remove(key)
		}
		c.misses.Add(1)
		return nil
	}
	c.hits.Add(1)
	return e.msg.Copy()
}

// Set 写入缓存，ttl=0 使用默认 TTL
func (c *Cache) Set(key string, msg *dns.Msg, ttl time.Duration) {
	if ttl <= 0 {
		ttl = c.defaultTTL
	}
	c.lru.Add(key, &entry{msg: msg.Copy(), expiresAt: time.Now().Add(ttl)})
}

// Flush 清空所有缓存
func (c *Cache) Flush() {
	c.lru.Purge()
}

// Stats 返回当前统计数据
func (c *Cache) Stats() Stats {
	hits := c.hits.Load()
	misses := c.misses.Load()
	total := hits + misses
	hitRate := 0.0
	if total > 0 {
		hitRate = float64(hits) / float64(total)
	}
	return Stats{
		Hits:    hits,
		Misses:  misses,
		Size:    c.lru.Len(),
		HitRate: hitRate,
	}
}

// Key 生成缓存键
func Key(qname string, qtype uint16) string {
	return qname + ":" + dns.TypeToString[qtype]
}

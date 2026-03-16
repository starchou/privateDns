// Package model 零依赖共享类型 — 所有模块的共同语言
package model

import "time"

// ===========================
//  DNS 记录
// ===========================

// DNSRecord 自定义 DNS 记录，映射到 sqlite dns_records 表
type DNSRecord struct {
	ID          int64     `json:"id"`
	Domain      string    `json:"domain"`      // FQDN 含尾点，如 "host.internal."
	Type        string    `json:"type"`        // A/AAAA/CNAME/TXT/MX/SRV
	Value       string    `json:"value"`
	TTL         uint32    `json:"ttl"`
	Description string    `json:"description"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ===========================
//  Tailscale
// ===========================

// TailscaleNode 来自 tailscale status --json 解析的节点信息
type TailscaleNode struct {
	Hostname string // 机器名
	IP       string // 100.x.x.x
}

// ===========================
//  缓存
// ===========================

// CacheEntry 缓存条目，存储 DNS RR 序列化结果
type CacheEntry struct {
	Records   []string  // dns.RR.String() 序列化存储
	ExpiresAt time.Time
	Source    string // "custom" | "tailscale" | "upstream"
}

// Expired 判断缓存是否过期
func (e *CacheEntry) Expired() bool {
	return time.Now().After(e.ExpiresAt)
}

// ===========================
//  查询日志
// ===========================

// QueryLog 记录每次 DNS 查询
type QueryLog struct {
	Domain    string
	Type      string
	Source    string // resolver 名称
	CacheHit  bool
	Latency   time.Duration
	Timestamp time.Time
}

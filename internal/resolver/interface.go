// Package resolver Resolver 接口 — 整个解析链的契约
package resolver

import (
	"context"

	"github.com/miekg/dns"
)

// Resolver 单一解析源接口
// 返回规则：
//   (records, nil) = 命中，返回结果
//   (nil, nil)     = 不知道，继续下一个 — 消除 if/else 的核心信号
//   (nil, err)     = 出错，停止整条链
type Resolver interface {
	Resolve(ctx context.Context, qname string, qtype uint16) ([]dns.RR, error)
	Name() string // "custom" | "tailscale" | "upstream"，用于日志
}

// Package resolver ChainResolver — 无分支路由核心
// 设计哲学：数据源顺序即决策逻辑，无一个 if/else
package resolver

import (
	"context"

	"github.com/miekg/dns"
)

// ChainResolver 顺序迭代 []Resolver，首个非空即返回
type ChainResolver struct {
	resolvers []Resolver
}

// NewChain 创建解析链
func NewChain(resolvers []Resolver) *ChainResolver {
	return &ChainResolver{resolvers: resolvers}
}

// Resolve 顺序查询，(nil, nil) = 静默跳过继续，有结果即返回
// 返回额外的 source 字符串，用于日志/缓存标注
func (c *ChainResolver) Resolve(ctx context.Context, qname string, qtype uint16) ([]dns.RR, string, error) {
	for _, r := range c.resolvers {
		records, err := r.Resolve(ctx, qname, qtype)
		if err != nil {
			return nil, "", err
		}
		if len(records) > 0 {
			return records, r.Name(), nil
		}
	}
	return nil, "nxdomain", nil
}

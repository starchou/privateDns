// Package resolver upstream resolver — 上游 DNS fallback
package resolver

import (
	"context"
	"fmt"

	"github.com/miekg/dns"
)

// UpstreamResolver 向上游 DNS 服务器转发查询
type UpstreamResolver struct {
	servers []string
	client  *dns.Client
}

// NewUpstream 创建上游 resolver，servers 为 "host:port" 列表
func NewUpstream(servers []string) *UpstreamResolver {
	return &UpstreamResolver{
		servers: servers,
		client:  &dns.Client{},
	}
}

func (r *UpstreamResolver) Name() string { return "upstream" }

// Resolve 依次尝试上游服务器，首个成功即返回
func (r *UpstreamResolver) Resolve(_ context.Context, qname string, qtype uint16) ([]dns.RR, error) {
	msg := newQuery(qname, qtype)

	for _, srv := range r.servers {
		resp, _, err := r.client.Exchange(msg, srv)
		if err != nil {
			continue
		}
		if resp.Rcode != dns.RcodeSuccess {
			continue
		}
		return resp.Answer, nil
	}
	return nil, fmt.Errorf("all upstream servers failed for %s", qname)
}

func newQuery(qname string, qtype uint16) *dns.Msg {
	m := new(dns.Msg)
	m.SetQuestion(qname, qtype)
	m.RecursionDesired = true
	return m
}

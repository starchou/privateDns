// Package resolver tailscale resolver — 机器名 → 100.x.x.x
package resolver

import (
	"context"
	"net"
	"strings"

	"github.com/miekg/dns"

	"github.com/starchou/privateDns/internal/tailscale"
)

// TailscaleResolver 查 Tailscale syncer，将机器名解析为 Tailscale IP
type TailscaleResolver struct {
	syncer *tailscale.Syncer
}

// NewTailscale 创建 Tailscale resolver
func NewTailscale(syncer *tailscale.Syncer) *TailscaleResolver {
	return &TailscaleResolver{syncer: syncer}
}

func (r *TailscaleResolver) Name() string { return "tailscale" }

// Resolve 仅处理 A 查询，将 FQDN 首部作为 hostname 查询
func (r *TailscaleResolver) Resolve(_ context.Context, qname string, qtype uint16) ([]dns.RR, error) {
	if qtype != dns.TypeA {
		return nil, nil
	}

	hostname := extractHostname(qname)
	node, ok := r.syncer.Lookup(hostname)
	if !ok {
		return nil, nil
	}

	ip := net.ParseIP(node.IP).To4()
	if ip == nil {
		return nil, nil
	}

	rr := &dns.A{
		Hdr: dns.RR_Header{
			Name:   qname,
			Rrtype: dns.TypeA,
			Class:  dns.ClassINET,
			Ttl:    60,
		},
		A: ip,
	}
	return []dns.RR{rr}, nil
}

// extractHostname 从 FQDN 中提取第一个标签作为 hostname
// "myhost.ts.internal." → "myhost"
func extractHostname(fqdn string) string {
	trimmed := strings.TrimSuffix(fqdn, ".")
	parts := strings.SplitN(trimmed, ".", 2)
	return parts[0]
}

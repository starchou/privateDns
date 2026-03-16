// Package resolver custom resolver — 查自定义 SQLite 记录
package resolver

import (
	"context"
	"net"

	"github.com/miekg/dns"

	"github.com/starchou/privateDns/internal/model"
	"github.com/starchou/privateDns/internal/store"
)

// CustomResolver 从 RecordStore 解析自定义 DNS 记录
type CustomResolver struct {
	store store.RecordStore
}

// NewCustom 创建自定义记录 resolver
func NewCustom(s store.RecordStore) *CustomResolver {
	return &CustomResolver{store: s}
}

func (r *CustomResolver) Name() string { return "custom" }

// Resolve 查 store，DNSRecord → dns.RR
func (r *CustomResolver) Resolve(_ context.Context, qname string, qtype uint16) ([]dns.RR, error) {
	typeName, ok := dns.TypeToString[qtype]
	if !ok {
		return nil, nil
	}

	records, err := r.store.Lookup(qname, typeName)
	if err != nil {
		return nil, err
	}

	rrs := make([]dns.RR, 0, len(records))
	for _, rec := range records {
		rr := toRR(rec)
		if rr != nil {
			rrs = append(rrs, rr)
		}
	}
	return rrs, nil
}

// toRR 将 DNSRecord 转换为 dns.RR，不支持的类型返回 nil
func toRR(rec model.DNSRecord) dns.RR {
	hdr := dns.RR_Header{Name: rec.Domain, Ttl: rec.TTL, Class: dns.ClassINET}
	switch rec.Type {
	case "A":
		hdr.Rrtype = dns.TypeA
		return &dns.A{Hdr: hdr, A: net.ParseIP(rec.Value).To4()}
	case "AAAA":
		hdr.Rrtype = dns.TypeAAAA
		return &dns.AAAA{Hdr: hdr, AAAA: net.ParseIP(rec.Value)}
	case "CNAME":
		hdr.Rrtype = dns.TypeCNAME
		return &dns.CNAME{Hdr: hdr, Target: dns.Fqdn(rec.Value)}
	case "TXT":
		hdr.Rrtype = dns.TypeTXT
		return &dns.TXT{Hdr: hdr, Txt: []string{rec.Value}}
	default:
		return nil
	}
}

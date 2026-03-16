// Package dns DNS Server — 查询入口，集成 cache + chain
package dns

import (
	"context"
	"log"
	"time"

	"github.com/miekg/dns"

	"github.com/starchou/privateDns/internal/cache"
	"github.com/starchou/privateDns/internal/resolver"
)

// Server UDP DNS 服务器
type Server struct {
	listen string
	cache  *cache.Cache
	chain  *resolver.ChainResolver
	srv    *dns.Server
}

// New 创建 DNS 服务器
func New(listen string, c *cache.Cache, chain *resolver.ChainResolver) *Server {
	s := &Server{listen: listen, cache: c, chain: chain}
	s.srv = &dns.Server{
		Addr:    listen,
		Net:     "udp",
		Handler: s,
	}
	return s
}

// Start 启动 UDP 监听
func (s *Server) Start() error {
	log.Printf("dns server listening on %s (udp)", s.listen)
	return s.srv.ListenAndServe()
}

// Stop 优雅关闭
func (s *Server) Stop() {
	_ = s.srv.Shutdown()
}

// ServeDNS 实现 dns.Handler 接口
func (s *Server) ServeDNS(w dns.ResponseWriter, r *dns.Msg) {
	if len(r.Question) == 0 {
		return
	}
	q := r.Question[0]
	key := cache.Key(q.Name, q.Qtype)

	// ----- 缓存命中 -----
	if cached := s.cache.Get(key); cached != nil {
		cached.Id = r.Id
		_ = w.WriteMsg(cached)
		return
	}

	// ----- 解析链 -----
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	records, source, err := s.chain.Resolve(ctx, q.Name, q.Qtype)
	latency := time.Since(start)

	resp := new(dns.Msg)
	resp.SetReply(r)
	resp.RecursionAvailable = true

	if err != nil {
		log.Printf("resolve %s: %v", q.Name, err)
		resp.SetRcode(r, dns.RcodeServerFailure)
		_ = w.WriteMsg(resp)
		return
	}

	resp.Answer = records

	// ----- 写缓存 -----
	if len(records) > 0 {
		ttl := minTTL(records)
		s.cache.Set(key, resp, time.Duration(ttl)*time.Second)
	}

	log.Printf("query %s %s → %s (%dms %d answers)",
		dns.TypeToString[q.Qtype], q.Name, source, latency.Milliseconds(), len(records))

	_ = w.WriteMsg(resp)
}

// minTTL 取所有 RR 中最小的 TTL，用于缓存过期
func minTTL(rrs []dns.RR) uint32 {
	min := rrs[0].Header().Ttl
	for _, rr := range rrs[1:] {
		if t := rr.Header().Ttl; t < min {
			min = t
		}
	}
	return min
}

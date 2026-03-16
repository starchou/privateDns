package resolver_test

import (
	"context"
	"errors"
	"testing"

	"github.com/miekg/dns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/starchou/privateDns/internal/resolver"
)

// ===========================
//  测试用 stub Resolver
// ===========================

type stubResolver struct {
	name    string
	records []dns.RR
	err     error
}

func (s *stubResolver) Name() string { return s.name }
func (s *stubResolver) Resolve(_ context.Context, _ string, _ uint16) ([]dns.RR, error) {
	return s.records, s.err
}

func makeA(name string) dns.RR {
	return &dns.A{
		Hdr: dns.RR_Header{Name: name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 300},
		A:   []byte{1, 1, 1, 1},
	}
}

// ===========================
//  ChainResolver 测试
// ===========================

func TestChain_FirstHit(t *testing.T) {
	first := &stubResolver{name: "first", records: []dns.RR{makeA("test.")}}
	second := &stubResolver{name: "second"}

	chain := resolver.NewChain([]resolver.Resolver{first, second})
	records, source, err := chain.Resolve(context.Background(), "test.", dns.TypeA)

	require.NoError(t, err)
	assert.Equal(t, "first", source)
	assert.Len(t, records, 1)
}

func TestChain_Skip_And_Fallback(t *testing.T) {
	first := &stubResolver{name: "miss", records: nil}  // nil = 跳过
	second := &stubResolver{name: "hit", records: []dns.RR{makeA("test.")}}

	chain := resolver.NewChain([]resolver.Resolver{first, second})
	records, source, err := chain.Resolve(context.Background(), "test.", dns.TypeA)

	require.NoError(t, err)
	assert.Equal(t, "hit", source)
	assert.Len(t, records, 1)
}

func TestChain_NXDomain(t *testing.T) {
	chain := resolver.NewChain([]resolver.Resolver{
		&stubResolver{name: "a"},
		&stubResolver{name: "b"},
	})
	records, source, err := chain.Resolve(context.Background(), "nope.", dns.TypeA)

	require.NoError(t, err)
	assert.Equal(t, "nxdomain", source)
	assert.Empty(t, records)
}

func TestChain_ErrorStops(t *testing.T) {
	boom := &stubResolver{name: "boom", err: errors.New("network timeout")}
	fallback := &stubResolver{name: "fallback", records: []dns.RR{makeA("test.")}}

	chain := resolver.NewChain([]resolver.Resolver{boom, fallback})
	_, _, err := chain.Resolve(context.Background(), "test.", dns.TypeA)

	assert.Error(t, err)
}

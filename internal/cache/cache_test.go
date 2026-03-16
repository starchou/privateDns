package cache_test

import (
	"testing"
	"time"

	"github.com/miekg/dns"
	"github.com/stretchr/testify/assert"

	"github.com/starchou/privateDns/internal/cache"
)

func newMsg(name string) *dns.Msg {
	m := new(dns.Msg)
	m.SetQuestion(name, dns.TypeA)
	m.Answer = []dns.RR{
		&dns.A{
			Hdr: dns.RR_Header{Name: name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 300},
			A:   []byte{1, 2, 3, 4},
		},
	}
	return m
}

func TestGetSet(t *testing.T) {
	c := cache.New(100, 5*time.Minute)

	key := cache.Key("google.com.", dns.TypeA)
	assert.Nil(t, c.Get(key))

	c.Set(key, newMsg("google.com."), 0)
	assert.NotNil(t, c.Get(key))
}

func TestExpiry(t *testing.T) {
	c := cache.New(100, 5*time.Minute)
	key := cache.Key("expire.test.", dns.TypeA)

	c.Set(key, newMsg("expire.test."), 1*time.Millisecond)
	time.Sleep(5 * time.Millisecond)
	assert.Nil(t, c.Get(key))
}

func TestFlush(t *testing.T) {
	c := cache.New(100, 5*time.Minute)
	key := cache.Key("flush.test.", dns.TypeA)

	c.Set(key, newMsg("flush.test."), 0)
	c.Flush()
	assert.Nil(t, c.Get(key))
}

func TestStats(t *testing.T) {
	c := cache.New(100, 5*time.Minute)
	key := cache.Key("stats.test.", dns.TypeA)

	c.Get(key)            // miss
	c.Set(key, newMsg("stats.test."), 0)
	c.Get(key)            // hit
	c.Get(key)            // hit

	stats := c.Stats()
	assert.Equal(t, uint64(2), stats.Hits)
	assert.Equal(t, uint64(1), stats.Misses)
	assert.InDelta(t, 0.666, stats.HitRate, 0.01)
}

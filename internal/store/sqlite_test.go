package store_test

import (
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/starchou/privateDns/internal/model"
	"github.com/starchou/privateDns/internal/store"
)

func newTestStore(t *testing.T) *store.SQLiteStore {
	t.Helper()
	f, err := os.CreateTemp("", "dns-test-*.db")
	require.NoError(t, err)
	f.Close()
	t.Cleanup(func() { os.Remove(f.Name()) })

	s, err := store.New(f.Name())
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func TestCRUD(t *testing.T) {
	s := newTestStore(t)

	// Create
	r := &model.DNSRecord{
		Domain:  "myhost.internal.",
		Type:    "A",
		Value:   "192.168.1.10",
		TTL:     300,
		Enabled: true,
	}
	require.NoError(t, s.Create(r))
	assert.Greater(t, r.ID, int64(0))

	// Get
	got, err := s.Get(r.ID)
	require.NoError(t, err)
	assert.Equal(t, r.Domain, got.Domain)
	assert.Equal(t, r.Value, got.Value)

	// Update
	got.Value = "192.168.1.20"
	require.NoError(t, s.Update(got))

	updated, _ := s.Get(r.ID)
	assert.Equal(t, "192.168.1.20", updated.Value)

	// Lookup (热路径)
	records, err := s.Lookup("myhost.internal.", "A")
	require.NoError(t, err)
	assert.Len(t, records, 1)
	assert.Equal(t, "192.168.1.20", records[0].Value)

	// Delete
	require.NoError(t, s.Delete(r.ID))
	records, _ = s.Lookup("myhost.internal.", "A")
	assert.Empty(t, records)
}

func TestLookupEnabledOnly(t *testing.T) {
	s := newTestStore(t)

	enabled := &model.DNSRecord{Domain: "host.test.", Type: "A", Value: "1.1.1.1", TTL: 60, Enabled: true}
	disabled := &model.DNSRecord{Domain: "host.test.", Type: "A", Value: "2.2.2.2", TTL: 60, Enabled: false}
	require.NoError(t, s.Create(enabled))
	require.NoError(t, s.Create(disabled))

	records, err := s.Lookup("host.test.", "A")
	require.NoError(t, err)
	assert.Len(t, records, 1)
	assert.Equal(t, "1.1.1.1", records[0].Value)
}

func TestList(t *testing.T) {
	s := newTestStore(t)

	for i := range 5 {
		r := &model.DNSRecord{Domain: "host.test.", Type: "A", Value: "1.1.1." + strconv.Itoa(i+1), TTL: 60, Enabled: true}
		_ = s.Create(r)
	}

	records, total, err := s.List("host.test.", "", 1, 3)
	require.NoError(t, err)
	assert.Equal(t, 5, total)
	assert.Len(t, records, 3)
}

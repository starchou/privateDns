// Package store 持久层接口
package store

import "github.com/starchou/privateDns/internal/model"

// RecordStore DNS 记录存储接口
// 依赖此接口而非具体实现，便于测试替换
type RecordStore interface {
	List(domain, recordType string, page, limit int) ([]model.DNSRecord, int, error)
	Get(id int64) (*model.DNSRecord, error)
	Create(r *model.DNSRecord) error
	Update(r *model.DNSRecord) error
	Delete(id int64) error
	// Lookup 热路径：按域名+类型查找启用的记录
	Lookup(domain, recordType string) ([]model.DNSRecord, error)
	Close() error
}

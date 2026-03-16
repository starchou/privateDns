// Package store SQLite 实现 — 纯 Go，无 CGO，支持交叉编译
package store

import (
	"database/sql"
	"time"

	"github.com/starchou/privateDns/internal/model"

	_ "modernc.org/sqlite"
)

// SQLiteStore RecordStore 的 SQLite 实现
type SQLiteStore struct {
	db *sql.DB
}

// New 打开 SQLite 数据库并完成 schema 迁移
func New(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite 单写者
	s := &SQLiteStore{db: db}
	return s, s.migrate()
}

// ===========================
//  schema 迁移
// ===========================

const schema = `
CREATE TABLE IF NOT EXISTS dns_records (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    domain      TEXT    NOT NULL,
    type        TEXT    NOT NULL,
    value       TEXT    NOT NULL,
    ttl         INTEGER NOT NULL DEFAULT 300,
    description TEXT    DEFAULT '',
    enabled     INTEGER NOT NULL DEFAULT 1,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_domain_type_val ON dns_records(domain, type, value);
CREATE INDEX IF NOT EXISTS idx_domain_enabled ON dns_records(domain) WHERE enabled = 1;
`

func (s *SQLiteStore) migrate() error {
	_, err := s.db.Exec(schema)
	return err
}

// ===========================
//  CRUD
// ===========================

// List 分页列表，支持按 domain/type 过滤
func (s *SQLiteStore) List(domain, recordType string, page, limit int) ([]model.DNSRecord, int, error) {
	offset := (page - 1) * limit

	rows, err := s.db.Query(
		`SELECT id,domain,type,value,ttl,description,enabled,created_at,updated_at
		 FROM dns_records
		 WHERE (domain = ? OR ? = '') AND (type = ? OR ? = '')
		 ORDER BY id DESC LIMIT ? OFFSET ?`,
		domain, domain, recordType, recordType, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	records := make([]model.DNSRecord, 0)
	for rows.Next() {
		r, err := scanRecord(rows)
		if err != nil {
			return nil, 0, err
		}
		records = append(records, r)
	}

	var total int
	err = s.db.QueryRow(
		`SELECT COUNT(*) FROM dns_records WHERE (domain = ? OR ? = '') AND (type = ? OR ? = '')`,
		domain, domain, recordType, recordType,
	).Scan(&total)
	return records, total, err
}

// Get 按 ID 查单条
func (s *SQLiteStore) Get(id int64) (*model.DNSRecord, error) {
	row := s.db.QueryRow(
		`SELECT id,domain,type,value,ttl,description,enabled,created_at,updated_at
		 FROM dns_records WHERE id = ?`, id,
	)
	r, err := scanRecord(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &r, err
}

// Create 插入新记录，自动填充 ID
func (s *SQLiteStore) Create(r *model.DNSRecord) error {
	now := time.Now()
	res, err := s.db.Exec(
		`INSERT INTO dns_records(domain,type,value,ttl,description,enabled,created_at,updated_at)
		 VALUES(?,?,?,?,?,?,?,?)`,
		r.Domain, r.Type, r.Value, r.TTL, r.Description, boolToInt(r.Enabled), now, now,
	)
	if err != nil {
		return err
	}
	r.ID, _ = res.LastInsertId()
	r.CreatedAt = now
	r.UpdatedAt = now
	return nil
}

// Update 更新记录
func (s *SQLiteStore) Update(r *model.DNSRecord) error {
	now := time.Now()
	_, err := s.db.Exec(
		`UPDATE dns_records SET domain=?,type=?,value=?,ttl=?,description=?,enabled=?,updated_at=? WHERE id=?`,
		r.Domain, r.Type, r.Value, r.TTL, r.Description, boolToInt(r.Enabled), now, r.ID,
	)
	r.UpdatedAt = now
	return err
}

// Delete 按 ID 删除
func (s *SQLiteStore) Delete(id int64) error {
	_, err := s.db.Exec(`DELETE FROM dns_records WHERE id = ?`, id)
	return err
}

// Lookup 热路径：查启用的记录，domain 为 FQDN 含尾点
func (s *SQLiteStore) Lookup(domain, recordType string) ([]model.DNSRecord, error) {
	rows, err := s.db.Query(
		`SELECT id,domain,type,value,ttl,description,enabled,created_at,updated_at
		 FROM dns_records WHERE domain=? AND type=? AND enabled=1`,
		domain, recordType,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]model.DNSRecord, 0)
	for rows.Next() {
		r, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, nil
}

// Close 关闭数据库连接
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

// ===========================
//  内部工具
// ===========================

type scanner interface {
	Scan(dest ...any) error
}

func scanRecord(s scanner) (model.DNSRecord, error) {
	var r model.DNSRecord
	var enabled int
	err := s.Scan(&r.ID, &r.Domain, &r.Type, &r.Value, &r.TTL, &r.Description, &enabled, &r.CreatedAt, &r.UpdatedAt)
	r.Enabled = enabled == 1
	return r, err
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

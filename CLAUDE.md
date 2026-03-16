# fundayDns — 智能内网 DNS 服务器

## 核心哲学

`ChainResolver` 消除所有分支判断。数据源顺序即决策逻辑：
- `(records, nil)` = 命中，返回
- `(nil, nil)` = 不知道，跳过
- `(nil, err)` = 出错，停止

## 目录结构

```
fundayDns/
├── main.go                     # 装配入口：store→cache→tailscale→chain→dns+http
├── config.yaml                 # 默认配置
└── internal/
    ├── model/model.go          # 零依赖叶节点：DNSRecord, TailscaleNode, CacheEntry
    ├── config/config.go        # Viper 配置加载，YAML + 环境变量覆盖
    ├── store/
    │   ├── interface.go        # RecordStore 接口
    │   └── sqlite.go           # modernc.org/sqlite（无CGO，支持交叉编译）
    ├── cache/cache.go          # LRU + atomic 命中率统计
    ├── tailscale/syncer.go     # tailscale status --json 解析，后台周期刷新
    ├── resolver/
    │   ├── interface.go        # Resolver 接口 + (nil,nil) 语义约定
    │   ├── chain.go            # ChainResolver：无分支顺序路由
    │   ├── custom.go           # SQLite 自定义记录 → dns.RR
    │   ├── tailscale.go        # 机器名 → 100.x.x.x A 记录
    │   └── upstream.go         # 上游 DNS 转发 fallback
    ├── dns/server.go           # UDP Handler: cache → chain → reply
    └── api/
        ├── handler.go          # Gin 路由: /api/records, /api/cache, /api/tailscale
        └── middleware.go       # 请求日志 + panic recover
```

## 依赖方向（单向，model 是叶节点）

```
main → config, store, cache, tailscale, resolver, dns, api
model ← 所有模块（零依赖）
resolver/custom → store
resolver/tailscale → tailscale/syncer
dns/server → cache, resolver/chain
api/handler → store, cache, tailscale/syncer
```

## 启动

```bash
sudo go run . -config config.yaml

# DNS 验证
dig @127.0.0.1 google.com
curl -X POST http://localhost:8080/api/records \
  -H 'Content-Type: application/json' \
  -d '{"domain":"myhost.internal.","type":"A","value":"192.168.1.10","ttl":300}'
```

## HTTP API

```
GET    /api/records          ?domain=&type=&page=&limit=
POST   /api/records
GET    /api/records/:id
PUT    /api/records/:id
DELETE /api/records/:id
GET    /api/cache/stats
DELETE /api/cache
GET    /api/tailscale/status
POST   /api/tailscale/sync
GET    /api/health
```

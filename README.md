# privateDns

智能内网 DNS 服务器，支持自定义记录、Tailscale 节点自动同步、LRU 缓存和 HTTP 管理 API。

## 架构

`ChainResolver` 消除所有分支判断，数据源顺序即决策逻辑：

```
cache → custom records (SQLite) → tailscale nodes → upstream DNS
```

每个 Resolver 返回三种语义：
- `(records, nil)` — 命中，立即返回
- `(nil, nil)` — 未知，跳过到下一个
- `(nil, err)` — 出错，终止链路

## 目录结构

```
privateDns/
├── main.go                     # 装配入口
├── config.yaml                 # 默认配置
└── internal/
    ├── model/model.go          # 零依赖数据模型
    ├── config/config.go        # Viper 配置（YAML + 环境变量）
    ├── store/                  # SQLite 记录持久化（无 CGO）
    ├── cache/cache.go          # LRU + atomic 命中率统计
    ├── tailscale/syncer.go     # Tailscale 节点后台同步
    ├── resolver/               # Chain + Custom + Tailscale + Upstream
    ├── dns/server.go           # UDP DNS Handler
    └── api/                    # Gin HTTP 管理接口
```

## 快速开始

```bash
# 启动（需要 sudo 绑定 53 端口）
sudo go run . -config config.yaml

# 验证 DNS 解析
dig @127.0.0.1 google.com

# 添加自定义记录
curl -X POST http://localhost:8080/api/records \
  -H 'Content-Type: application/json' \
  -d '{"domain":"myhost.internal.","type":"A","value":"192.168.1.10","ttl":300}'
```

## HTTP API

| Method | Path | 说明 |
|--------|------|------|
| GET | `/api/records` | 查询记录（支持 domain/type/page/limit） |
| POST | `/api/records` | 创建记录 |
| GET | `/api/records/:id` | 获取单条记录 |
| PUT | `/api/records/:id` | 更新记录 |
| DELETE | `/api/records/:id` | 删除记录 |
| GET | `/api/cache/stats` | 缓存命中率统计 |
| DELETE | `/api/cache` | 清空缓存 |
| GET | `/api/tailscale/status` | Tailscale 节点列表 |
| POST | `/api/tailscale/sync` | 手动触发节点同步 |
| GET | `/api/health` | 健康检查 |

## 技术栈

- **DNS**: [miekg/dns](https://github.com/miekg/dns)
- **HTTP**: [gin-gonic/gin](https://github.com/gin-gonic/gin)
- **SQLite**: [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)（纯 Go，无 CGO，支持交叉编译）
- **Config**: [spf13/viper](https://github.com/spf13/viper)
- **Cache**: [hashicorp/golang-lru](https://github.com/hashicorp/golang-lru)

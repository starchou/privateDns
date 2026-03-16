// Package api Gin 路由: CRUD records, cache stats/flush, tailscale sync
package api

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/miekg/dns"

	"github.com/starchou/privateDns/internal/cache"
	"github.com/starchou/privateDns/internal/model"
	"github.com/starchou/privateDns/internal/store"
	"github.com/starchou/privateDns/internal/tailscale"
)

// Server HTTP Admin API 服务
type Server struct {
	listen  string
	store   store.RecordStore
	cache   *cache.Cache
	syncer  *tailscale.Syncer
	httpSrv *http.Server
}

// New 创建 HTTP 服务，注册所有路由
func New(listen string, s store.RecordStore, c *cache.Cache, ts *tailscale.Syncer) *Server {
	srv := &Server{listen: listen, store: s, cache: c, syncer: ts}
	srv.httpSrv = &http.Server{Addr: listen, Handler: srv.router()}
	return srv
}

// Start 启动 HTTP 监听
func (s *Server) Start() error {
	return s.httpSrv.ListenAndServe()
}

// Stop 优雅关闭
func (s *Server) Stop(ctx context.Context) {
	_ = s.httpSrv.Shutdown(ctx)
}

// router 装配所有路由
func (s *Server) router() http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(Logger(), Recovery())

	api := r.Group("/api")

	// 健康检查
	api.GET("/health", s.health)

	// DNS 记录 CRUD
	records := api.Group("/records")
	records.GET("", s.listRecords)
	records.POST("", s.createRecord)
	records.GET("/:id", s.getRecord)
	records.PUT("/:id", s.updateRecord)
	records.DELETE("/:id", s.deleteRecord)

	// 缓存管理
	api.GET("/cache/stats", s.cacheStats)
	api.DELETE("/cache", s.flushCache)

	// Tailscale
	api.GET("/tailscale/status", s.tailscaleStatus)
	api.POST("/tailscale/sync", s.tailscaleSync)

	return r
}

// ===========================
//  健康检查
// ===========================

func (s *Server) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// ===========================
//  DNS 记录 CRUD
// ===========================

func (s *Server) listRecords(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 { page = 1 }
	if limit < 1 || limit > 100 { limit = 20 }

	records, total, err := s.store.List(c.Query("domain"), c.Query("type"), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errResp(err))
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": records, "total": total, "page": page, "limit": limit})
}

func (s *Server) createRecord(c *gin.Context) {
	var r model.DNSRecord
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, errResp(err))
		return
	}
	r.Domain = dns.Fqdn(r.Domain) // 统一补齐 FQDN 尾点
	r.Enabled = true
	if err := s.store.Create(&r); err != nil {
		c.JSON(http.StatusInternalServerError, errResp(err))
		return
	}
	c.JSON(http.StatusCreated, r)
}

func (s *Server) getRecord(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, errResp(err))
		return
	}
	r, err := s.store.Get(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errResp(err))
		return
	}
	if r == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, r)
}

func (s *Server) updateRecord(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, errResp(err))
		return
	}
	var r model.DNSRecord
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, errResp(err))
		return
	}
	r.ID = id
	r.Domain = dns.Fqdn(r.Domain) // 统一补齐 FQDN 尾点
	if err := s.store.Update(&r); err != nil {
		c.JSON(http.StatusInternalServerError, errResp(err))
		return
	}
	c.JSON(http.StatusOK, r)
}

func (s *Server) deleteRecord(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, errResp(err))
		return
	}
	if err := s.store.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, errResp(err))
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

// ===========================
//  缓存管理
// ===========================

func (s *Server) cacheStats(c *gin.Context) {
	c.JSON(http.StatusOK, s.cache.Stats())
}

func (s *Server) flushCache(c *gin.Context) {
	s.cache.Flush()
	c.JSON(http.StatusOK, gin.H{"message": "cache flushed"})
}

// ===========================
//  Tailscale
// ===========================

func (s *Server) tailscaleStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"nodes": s.syncer.Nodes()})
}

func (s *Server) tailscaleSync(c *gin.Context) {
	s.syncer.Sync()
	c.JSON(http.StatusOK, gin.H{"nodes": s.syncer.Nodes()})
}

// ===========================
//  工具函数
// ===========================

func parseID(c *gin.Context) (int64, error) {
	return strconv.ParseInt(c.Param("id"), 10, 64)
}

func errResp(err error) gin.H {
	return gin.H{"error": err.Error()}
}

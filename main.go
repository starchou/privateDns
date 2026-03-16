// github.com/starchou/privateDns — 智能内网 DNS 服务器
// 架构：ChainResolver 消除所有分支判断，数据源顺序即决策逻辑
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/starchou/privateDns/internal/api"
	"github.com/starchou/privateDns/internal/cache"
	"github.com/starchou/privateDns/internal/config"
	dnsserver "github.com/starchou/privateDns/internal/dns"
	"github.com/starchou/privateDns/internal/resolver"
	"github.com/starchou/privateDns/internal/store"
	"github.com/starchou/privateDns/internal/tailscale"
)

func main() {
	cfgPath := flag.String("config", "config.yaml", "config file path")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	// ----- 持久层 -----
	db, err := store.New(cfg.DB.Path)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer db.Close()

	// ----- 缓存层 -----
	lru := cache.New(cfg.Cache.MaxEntries, cfg.Cache.TTL)

	// ----- Tailscale 同步 -----
	ts := tailscale.NewSyncer(cfg.Tailscale.SyncInterval)
	ts.Start()
	defer ts.Stop()

	// ----- Resolver 链 -----
	chain := resolver.NewChain([]resolver.Resolver{
		resolver.NewCustom(db),
		resolver.NewTailscale(ts),
		resolver.NewUpstream(cfg.DNS.Upstream),
	})

	// ----- DNS Server -----
	dnsSrv := dnsserver.New(cfg.DNS.Listen, lru, chain)

	// ----- HTTP Admin API -----
	httpSrv := api.New(cfg.HTTP.Listen, db, lru, ts)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		if err := dnsSrv.Start(); err != nil {
			log.Printf("dns server stopped: %v", err)
		}
	}()

	go func() {
		if err := httpSrv.Start(); err != nil {
			log.Printf("http server stopped: %v", err)
		}
	}()

	log.Printf("github.com/starchou/privateDns started — dns=%s http=%s", cfg.DNS.Listen, cfg.HTTP.Listen)
	<-ctx.Done()

	log.Println("shutting down...")
	dnsSrv.Stop()
	httpSrv.Stop(context.Background())
}

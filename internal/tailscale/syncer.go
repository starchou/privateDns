// Package tailscale 解析 tailscale status --json，后台 goroutine 周期刷新
package tailscale

import (
	"encoding/json"
	"log"
	"os/exec"
	"sync"
	"time"

	"github.com/starchou/privateDns/internal/model"
)

// Syncer 维护 Tailscale 节点缓存，后台定期刷新
type Syncer struct {
	mu           sync.RWMutex
	nodes        map[string]model.TailscaleNode // hostname → node
	syncInterval time.Duration
	stopCh       chan struct{}
}

// NewSyncer 创建 Syncer，syncInterval 为刷新周期
func NewSyncer(syncInterval time.Duration) *Syncer {
	return &Syncer{
		nodes:        make(map[string]model.TailscaleNode),
		syncInterval: syncInterval,
		stopCh:       make(chan struct{}),
	}
}

// Start 启动后台同步 goroutine
func (s *Syncer) Start() {
	s.sync() // 立即执行一次
	go s.loop()
}

// Stop 停止后台同步
func (s *Syncer) Stop() {
	close(s.stopCh)
}

// Lookup 按 hostname 查 Tailscale 节点
func (s *Syncer) Lookup(hostname string) (model.TailscaleNode, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	node, ok := s.nodes[hostname]
	return node, ok
}

// Nodes 返回所有节点列表（用于 API 展示）
func (s *Syncer) Nodes() []model.TailscaleNode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]model.TailscaleNode, 0, len(s.nodes))
	for _, n := range s.nodes {
		list = append(list, n)
	}
	return list
}

// Sync 手动触发一次同步（HTTP API 调用）
func (s *Syncer) Sync() {
	s.sync()
}

// ===========================
//  内部实现
// ===========================

func (s *Syncer) loop() {
	ticker := time.NewTicker(s.syncInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.sync()
		case <-s.stopCh:
			return
		}
	}
}

func (s *Syncer) sync() {
	nodes, err := fetchNodes()
	if err != nil {
		log.Printf("tailscale sync: %v", err)
		return
	}
	s.mu.Lock()
	s.nodes = nodes
	s.mu.Unlock()
	log.Printf("tailscale sync: %d nodes", len(nodes))
}

// tailscaleStatus 解析 tailscale status --json 输出的关键字段
type tailscaleStatus struct {
	Peer map[string]struct {
		HostName  string   `json:"HostName"`
		TailscaleIPs []string `json:"TailscaleIPs"`
	} `json:"Peer"`
	Self struct {
		HostName  string   `json:"HostName"`
		TailscaleIPs []string `json:"TailscaleIPs"`
	} `json:"Self"`
}

func fetchNodes() (map[string]model.TailscaleNode, error) {
	out, err := exec.Command("tailscale", "status", "--json").Output()
	if err != nil {
		return nil, err
	}

	var status tailscaleStatus
	if err := json.Unmarshal(out, &status); err != nil {
		return nil, err
	}

	nodes := make(map[string]model.TailscaleNode)
	addNode := func(hostname string, ips []string) {
		if len(ips) > 0 {
			nodes[hostname] = model.TailscaleNode{Hostname: hostname, IP: ips[0]}
		}
	}

	addNode(status.Self.HostName, status.Self.TailscaleIPs)
	for _, peer := range status.Peer {
		addNode(peer.HostName, peer.TailscaleIPs)
	}
	return nodes, nil
}

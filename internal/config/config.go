// Package config Viper 配置加载，Config struct
package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 全局配置结构
type Config struct {
	DNS       DNSConfig       `mapstructure:"dns"`
	Cache     CacheConfig     `mapstructure:"cache"`
	Tailscale TailscaleConfig `mapstructure:"tailscale"`
	HTTP      HTTPConfig      `mapstructure:"http"`
	DB        DBConfig        `mapstructure:"db"`
}

// DNSConfig DNS 服务配置
type DNSConfig struct {
	Listen   string   `mapstructure:"listen"`
	Upstream []string `mapstructure:"upstream"`
}

// CacheConfig 缓存配置
type CacheConfig struct {
	TTL        time.Duration `mapstructure:"ttl"`
	MaxEntries int           `mapstructure:"max_entries"`
}

// TailscaleConfig Tailscale 同步配置
type TailscaleConfig struct {
	SyncInterval time.Duration `mapstructure:"sync_interval"`
}

// HTTPConfig HTTP Admin API 配置
type HTTPConfig struct {
	Listen string `mapstructure:"listen"`
}

// DBConfig 数据库配置
type DBConfig struct {
	Path string `mapstructure:"path"`
}

// Load 从文件加载配置，path 为空则使用默认值
func Load(path string) (*Config, error) {
	v := viper.New()
	setDefaults(v)

	if path != "" {
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return nil, err
		}
	}

	v.SetEnvPrefix("DNS")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// setDefaults 内置默认配置，对应 config.yaml
func setDefaults(v *viper.Viper) {
	v.SetDefault("dns.listen", "0.0.0.0:53")
	v.SetDefault("dns.upstream", []string{"1.1.1.1:53", "8.8.8.8:53", "223.5.5.5:53"})
	v.SetDefault("cache.ttl", 300*time.Second)
	v.SetDefault("cache.max_entries", 10000)
	v.SetDefault("tailscale.sync_interval", 30*time.Second)
	v.SetDefault("http.listen", "0.0.0.0:8080")
	v.SetDefault("db.path", "./dns.db")
}

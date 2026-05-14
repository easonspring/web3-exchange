// Package config 应用配置管理。
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	MySQL    MySQLConfig    `yaml:"mysql"`
	Redis    RedisConfig    `yaml:"redis"`
	Matching MatchingConfig `yaml:"matching"`
	Chains   ChainsConfig   `yaml:"chains"`
	Log      LogConfig      `yaml:"log"`
}

type ServerConfig struct {
	Name    string `yaml:"name"`
	Port    int    `yaml:"port"`
	Mode    string `yaml:"mode"`
	Version string `yaml:"version"`
}

type MySQLConfig struct {
	DSN             string `yaml:"dsn"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime_seconds"`
}

type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type MatchingConfig struct {
	EngineType string `yaml:"engine_type"` // orderbook / amm
	QueueSize  int    `yaml:"queue_size"`
}

type ChainConfig struct {
	RPCURL    string `yaml:"rpc_url"`
	WSURL     string `yaml:"ws_url"`
	ChainID   int64  `yaml:"chain_id"`
	Confirmations int64 `yaml:"confirmations"`
}

type ChainsConfig struct {
	ETH      ChainConfig `yaml:"eth"`
	BSC      ChainConfig `yaml:"bsc"`
	Arbitrum ChainConfig `yaml:"arbitrum"`
}

type LogConfig struct {
	Level  string `yaml:"level"`
	Output string `yaml:"output"`
	Format string `yaml:"format"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}
	applyDefaults(cfg)
	return cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.MySQL.MaxOpenConns == 0 {
		cfg.MySQL.MaxOpenConns = 20
	}
	if cfg.MySQL.MaxIdleConns == 0 {
		cfg.MySQL.MaxIdleConns = 10
	}
	if cfg.Matching.QueueSize == 0 {
		cfg.Matching.QueueSize = 10000
	}
}

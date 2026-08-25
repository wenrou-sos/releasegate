// Package config 负责从环境变量加载并校验运行配置。
package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// StoreBackend 表示可选的存储后端。
type StoreBackend string

const (
	// StoreSQLite 使用 SQLite 文件持久化。
	StoreSQLite StoreBackend = "sqlite"
	// StoreMemory 使用进程内内存存储。
	StoreMemory StoreBackend = "memory"
)

// Config 聚合运行所需的全部配置项。
type Config struct {
	Addr            string
	Store           StoreBackend
	DBPath          string
	LogLevel        string
	ShutdownTimeout time.Duration
}

// Default 返回带安全默认值的配置。
func Default() Config {
	return Config{
		Addr:            ":8080",
		Store:           StoreSQLite,
		DBPath:          "releasegate.db",
		LogLevel:        "info",
		ShutdownTimeout: 10 * time.Second,
	}
}

// Load 从环境变量读取配置，缺失时回退到默认值。
func Load() Config {
	cfg := Default()
	if v := strings.TrimSpace(os.Getenv("RELEASEGATE_ADDR")); v != "" {
		cfg.Addr = v
	}
	if v := strings.TrimSpace(os.Getenv("RELEASEGATE_STORE")); v != "" {
		cfg.Store = StoreBackend(v)
	}
	if v := strings.TrimSpace(os.Getenv("RELEASEGATE_DB_PATH")); v != "" {
		cfg.DBPath = v
	}
	if v := strings.TrimSpace(os.Getenv("RELEASEGATE_LOG_LEVEL")); v != "" {
		cfg.LogLevel = v
	}
	if v := strings.TrimSpace(os.Getenv("RELEASEGATE_SHUTDOWN_TIMEOUT")); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.ShutdownTimeout = d
		}
	}
	return cfg
}

// Validate 校验配置，返回中文错误信息。
func (c Config) Validate() error {
	var problems []string
	if strings.TrimSpace(c.Addr) == "" {
		problems = append(problems, "监听地址不能为空")
	}
	switch c.Store {
	case StoreSQLite:
		if strings.TrimSpace(c.DBPath) == "" {
			problems = append(problems, "使用 sqlite 存储时数据库路径不能为空")
		}
	case StoreMemory:
	default:
		problems = append(problems, fmt.Sprintf("不支持的存储后端 %q", c.Store))
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		problems = append(problems, fmt.Sprintf("不支持的日志级别 %q", c.LogLevel))
	}
	if c.ShutdownTimeout <= 0 {
		problems = append(problems, "关停超时必须大于 0")
	}
	if len(problems) > 0 {
		return fmt.Errorf("配置校验失败: %s", strings.Join(problems, "；"))
	}
	return nil
}

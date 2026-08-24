package config

import (
	"os"
	"time"
)

// Config 后端配置
type Config struct {
	Addr                   string
	LogLevel               string
	EnableCORS             bool
	AgentToken             string
	AdminToken             string
	HeartbeatTTL           time.Duration
	HeartbeatInterval      time.Duration
	SchedulerTickInterval  time.Duration
	SchedulerBatchSize     int
	SchedulerPickTopK      int

	// === 数据库（GORM）===
	DBDriver   string // "sqlite" 或 "mysql"
	DBDSN      string // sqlite: 文件路径；mysql: user:pass@tcp(host:port)/dbname?...
	DBTablePrefix string // 表名前缀，如 "cdn_"
	DBLog      bool   // 是否打印 SQL
}

func env(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

func Load() *Config {
	cfg := &Config{
		Addr:                  env("PCDN_ADDR", ":8888"),
		LogLevel:              env("PCDN_LOG_LEVEL", "info"),
		EnableCORS:            true,
		AgentToken:            env("PCDN_AGENT_TOKEN", "agent-demo-token"),
		AdminToken:            env("PCDN_ADMIN_TOKEN", "admin-demo-token"),
		HeartbeatTTL:          30 * time.Second,
		HeartbeatInterval:     5 * time.Second,
		SchedulerTickInterval: 2 * time.Second,
		SchedulerBatchSize:    10,
		SchedulerPickTopK:     5,

		// 默认 MySQL（root:123456@127.0.0.1:3306/pcdn）。本地无 MySQL 时设置 PCDN_DB=sqlite 即可回退。
		DBDriver:      env("PCDN_DB", "mysql"),
		DBDSN:         env("PCDN_DSN", "root:123456@tcp(127.0.0.1:3306)/pcdn?charset=utf8mb4&parseTime=True&loc=Local"),
		DBTablePrefix: env("PCDN_DB_PREFIX", "cdn_"),
		DBLog:         env("PCDN_DB_LOG", "false") == "true",
	}
	return cfg
}


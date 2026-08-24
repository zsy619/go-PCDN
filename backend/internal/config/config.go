package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 全局配置
type Config struct {
	// HTTP 服务
	Addr string

	// 日志
	LogLevel string

	// 节点心跳与离线检测
	HeartbeatTTL time.Duration
	HeartbeatInterval time.Duration

	// 调度器
	SchedulerTickInterval time.Duration
	SchedulerBatchSize int
	SchedulerPickTopK int

	// 持久化
	StorePath string // BoltDB 路径，空则纯内存

	// 鉴权（MVP 简化为共享 token）
	AgentToken string
	AdminToken string

	// 是否启用 CORS（前端开发）
	EnableCORS bool
}

// Load 从环境变量加载配置
func Load() *Config {
	c := &Config{
		Addr: getEnv("PCDN_ADDR", ":8888"),
		LogLevel: getEnv("PCDN_LOG_LEVEL", "info"),
		HeartbeatTTL: getDurationEnv("PCDN_HEARTBEAT_TTL", 30*time.Second),
		HeartbeatInterval: getDurationEnv("PCDN_HEARTBEAT_INTERVAL", 5*time.Second),
		SchedulerTickInterval: getDurationEnv("PCDN_SCHEDULER_TICK", 2*time.Second),
		SchedulerBatchSize: getIntEnv("PCDN_SCHEDULER_BATCH", 32),
		SchedulerPickTopK: getIntEnv("PCDN_SCHEDULER_TOPK", 3),
		StorePath: getEnv("PCDN_STORE_PATH", ""),
		AgentToken: getEnv("PCDN_AGENT_TOKEN", "agent-demo-token"),
		AdminToken: getEnv("PCDN_ADMIN_TOKEN", "admin-demo-token"),
		EnableCORS: strings.EqualFold(strGetEnv("PCDN_ENABLE_CORS", "true"), "true"),
	}
	return c
}

func getEnv(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}

func strGetEnv(k, def string) string { return getEnv(k, def) }

func getIntEnv(k string, def int) int {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func getDurationEnv(k string, def time.Duration) time.Duration {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

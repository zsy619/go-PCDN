package handler

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gopcdn/backend/internal/pkg/response"
	"github.com/gopcdn/backend/internal/scheduler"
	"github.com/gopcdn/backend/internal/service"
	"github.com/gopcdn/backend/internal/store"
)

// StatsHandler 统计接口
type StatsHandler struct {
	st       store.Store
	scheduler *scheduler.Scheduler
}

// NewStatsHandler 创建处理器
func NewStatsHandler(st store.Store, sched *scheduler.Scheduler) *StatsHandler {
	return &StatsHandler{st: st, scheduler: sched}
}

// SetScheduler 注入 scheduler（用于在 main 中先占位后注入避免循环依赖）
func (h *StatsHandler) SetScheduler(s *scheduler.Scheduler) {
	h.scheduler = s
}

// Overview Dashboard 概览
// GET /api/v1/stats/overview
func (h *StatsHandler) Overview(_ context.Context, c *app.RequestContext) {
	response.OK(c, service.Overview(h.st))
}

// Decisions 调度决策日志
// GET /api/v1/stats/decisions
func (h *StatsHandler) Decisions(_ context.Context, c *app.RequestContext) {
	if h.scheduler == nil {
		response.OK(c, []any{})
		return
	}
	response.OK(c, h.scheduler.RecentDecisions())
}


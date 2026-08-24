package router

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/gopcdn/backend/internal/config"
	"github.com/gopcdn/backend/internal/handler"
	"github.com/gopcdn/backend/internal/middleware"
	"github.com/hertz-contrib/cors"
)

// Register 注册全部路由
func Register(h *server.Hertz, cfg *config.Config, nh *handler.NodeHandler, th *handler.TaskHandler, sh *handler.StatsHandler, bh *handler.BillingHandler, dh *handler.DecisionHandler) {
	if cfg.EnableCORS {
		h.Use(cors.New(cors.Config{
			AllowOrigins: []string{"*"},
			AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders: []string{"*"},
		}))
	}

	h.Use(middleware.Recovery())
	h.Use(middleware.Logger())

	// 健康检查
	h.GET("/healthz", func(_ context.Context, c *app.RequestContext) {
		c.JSON(consts.StatusOK, map[string]any{"ok": true})
	})

	v1 := h.Group("/api/v1")

	// ---- 节点（agent） token: agent-demo-token ----
	agentMiddleware := middleware.AuthToken(cfg.AgentToken)
	v1.POST("/nodes/register", nh.Register, agentMiddleware)
	v1.POST("/nodes/heartbeat", nh.Heartbeat, agentMiddleware)
	v1.POST("/agent/pull", th.AgentPull, agentMiddleware)
	v1.POST("/agent/report", th.AgentReport, agentMiddleware)

	// ---- 运营端（admin） token: admin-demo-token ----
	adminMiddleware := middleware.AuthToken(cfg.AdminToken)
	v1.GET("/nodes", nh.List, adminMiddleware)
	v1.GET("/nodes/realtime", nh.Realtime, adminMiddleware)
	v1.GET("/nodes/:id", nh.Get, adminMiddleware)
	v1.GET("/nodes/:id/assignments", nh.Assignments, adminMiddleware)
	v1.GET("/nodes/:id/events", nh.AssignmentEvents, adminMiddleware)
	v1.GET("/nodes/:id/timeline", nh.AssignmentTimeline, adminMiddleware)
	v1.GET("/nodes/:id/assignments/stats", nh.AssignmentStats, adminMiddleware)
	v1.DELETE("/nodes/:id", nh.Delete, adminMiddleware)
	v1.POST("/admin/seed-assignments", nh.SeedAssignments, adminMiddleware)

	v1.GET("/tasks", th.List, adminMiddleware)
	v1.POST("/tasks", th.Create, adminMiddleware)
	v1.GET("/tasks/:id", th.Get, adminMiddleware)

	v1.GET("/stats/overview", sh.Overview, adminMiddleware)
	v1.GET("/stats/decisions", sh.Decisions, adminMiddleware)

	// ---- 调度决策持久化历史（admin） ----
	v1.GET("/decisions", dh.List, adminMiddleware)
	v1.GET("/decisions/stats", dh.Stats, adminMiddleware)
	v1.GET("/decisions/timeline", dh.Timeline, adminMiddleware)
	v1.GET("/decisions/reasons", dh.SkipReasons, adminMiddleware)
	v1.GET("/decisions/by-node", dh.ByNode, adminMiddleware)
	v1.GET("/decisions/node/:node_id", dh.ByNodeID, adminMiddleware)
	v1.GET("/decisions/:id", dh.Detail, adminMiddleware)
	v1.POST("/admin/seed-decisions", dh.Seed, adminMiddleware)

	// ---- 运营辅助（admin） ----
	v1.POST("/admin/seed-tasks", th.SeedTasks, adminMiddleware)
	v1.POST("/admin/seed-billing", bh.SeedBilling, adminMiddleware)

	// ---- 计费（admin） ----
	v1.GET("/billing/tenants", bh.Tenants, adminMiddleware)
	v1.GET("/billing/usage", bh.Usage, adminMiddleware)
	v1.GET("/billing/daily", bh.DailyUsage, adminMiddleware)
	v1.GET("/billing/bills", bh.AllBills, adminMiddleware)
	v1.GET("/billing/bill/:tenant_id", bh.Bill, adminMiddleware)
	v1.GET("/billing/history/:tenant_id", bh.HistoryBill, adminMiddleware)
	v1.GET("/billing/tenant-history/:tenant_id", bh.TenantHistory, adminMiddleware)
	v1.GET("/billing/tenant/:id", bh.GetTenant, adminMiddleware)
	v1.POST("/billing/tenant", bh.UpsertTenant, adminMiddleware)
	v1.POST("/billing/generate", bh.GenerateBill, adminMiddleware)
	v1.POST("/billing/generate-all", bh.GenerateAll, adminMiddleware)
	v1.POST("/billing/mark-paid", bh.MarkPaid, adminMiddleware)
}

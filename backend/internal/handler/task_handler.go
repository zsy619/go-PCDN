package handler

import (
	"context"
	"errors"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gopcdn/backend/internal/pkg/response"
	"github.com/gopcdn/backend/internal/service"
)

// TaskHandler 任务 HTTP 处理器
type TaskHandler struct {
	svc *service.TaskService
}

// NewTaskHandler 创建处理器
func NewTaskHandler(svc *service.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

// Create 创建任务（运营端）
// POST /api/v1/tasks
func (h *TaskHandler) Create(_ context.Context, c *app.RequestContext) {
	var req service.CreateTaskReq
	if !response.MustBindJSON(c, &req) {
		return
	}
	t, err := h.svc.Create(req)
	if err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	response.OK(c, t)
}

// List 任务列表
// GET /api/v1/tasks
func (h *TaskHandler) List(_ context.Context, c *app.RequestContext) {
	response.OK(c, h.svc.List())
}

// Get 任务详情（含 assignments）
// GET /api/v1/tasks/:id
func (h *TaskHandler) Get(_ context.Context, c *app.RequestContext) {
	id := c.Param("id")
	t, ok := h.svc.Get(id)
	if !ok {
		response.Err(c, response.CodeNotFound, "task not found")
		return
	}
	asgns := h.svc.ListAssignments(id)
	response.OK(c, map[string]any{
		"task": t,
		"assignments": asgns,
	})
}

// AgentPull 节点拉取待执行任务
// POST /api/v1/agent/pull
func (h *TaskHandler) AgentPull(_ context.Context, c *app.RequestContext) {
	var req service.AgentPullReq
	if !response.MustBindJSON(c, &req) {
		return
	}
	items, err := h.svc.AgentPull(req)
	if err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	response.OK(c, items)
}

// AgentReport 节点回报
// POST /api/v1/agent/report
func (h *TaskHandler) AgentReport(_ context.Context, c *app.RequestContext) {
	var req service.AgentReportReq
	if !response.MustBindJSON(c, &req) {
		return
	}
	if err := h.svc.AgentReport(req); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Err(c, response.CodeNotFound, "assignment not found")
			return
		}
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	response.OK(c, map[string]any{"ok": true})
}

// SeedTasks 批量注入测试任务（用于演示 / 压测）
// POST /api/v1/admin/seed-tasks
// body: {"count": 100}
func (h *TaskHandler) SeedTasks(_ context.Context, c *app.RequestContext) {
	type req struct {
		Count int `json:"count"`
	}
	var r req
	c.BindAndValidate(&r) // 即使解析失败也用默认 100
	n := h.svc.Seed(r.Count)
	response.OK(c, map[string]any{"created": n})
}

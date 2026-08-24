package handler

import (
	"context"
	"errors"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gopcdn/backend/internal/pkg/response"
	"github.com/gopcdn/backend/internal/service"
)

// NodeHandler 节点 HTTP 处理器
type NodeHandler struct {
	svc *service.NodeService
}

// NewNodeHandler 创建处理器
func NewNodeHandler(svc *service.NodeService) *NodeHandler {
	return &NodeHandler{svc: svc}
}

// Register 节点注册
// POST /api/v1/nodes/register
func (h *NodeHandler) Register(_ context.Context, c *app.RequestContext) {
	var req service.RegisterReq
	if !response.MustBindJSON(c, &req) {
		return
	}
	n, err := h.svc.Register(req)
	if err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	response.OK(c, n)
}

// Heartbeat 节点心跳
// POST /api/v1/nodes/heartbeat
func (h *NodeHandler) Heartbeat(_ context.Context, c *app.RequestContext) {
	var req service.HeartbeatReq
	if !response.MustBindJSON(c, &req) {
		return
	}
	if err := h.svc.Heartbeat(req); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Err(c, response.CodeNotFound, "node not found")
			return
		}
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	response.OK(c, map[string]any{"ok": true})
}

// List 节点列表
// GET /api/v1/nodes
func (h *NodeHandler) List(_ context.Context, c *app.RequestContext) {
	response.OK(c, h.svc.List())
}

// Get 节点详情
// GET /api/v1/nodes/:id
func (h *NodeHandler) Get(_ context.Context, c *app.RequestContext) {
	id := c.Param("id")
	n, ok := h.svc.Get(id)
	if !ok {
		response.Err(c, response.CodeNotFound, "node not found")
		return
	}
	response.OK(c, n)
}

// Delete 删除节点
// DELETE /api/v1/nodes/:id
func (h *NodeHandler) Delete(_ context.Context, c *app.RequestContext) {
	id := c.Param("id")
	h.svc.Delete(id)
	response.OK(c, map[string]any{"ok": true})
}

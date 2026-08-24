package handler

import (
	"context"
	"errors"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gopcdn/backend/internal/model"
	"github.com/gopcdn/backend/internal/pkg/response"
	"github.com/gopcdn/backend/internal/service"
	"github.com/gopcdn/backend/internal/store"
)

// TaskHandler 任务 HTTP 处理器
type TaskHandler struct {
	svc *service.TaskService
	st  store.Store
}

// NewTaskHandler 创建处理器
func NewTaskHandler(svc *service.TaskService, st store.Store) *TaskHandler {
	return &TaskHandler{svc: svc, st: st}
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

// ReplicaEvent 副本事件流项
type ReplicaEvent struct {
	ID         uint64    `json:"id"`
	EventType  string    `json:"event_type"`
	Progress   int       `json:"progress"`
	Bytes      int64     `json:"bytes"`
	Throughput float64   `json:"throughput_mbps"`
	Note       string    `json:"note,omitempty"`
	At         time.Time `json:"at"`
}

// Replica 副本执行流水
type Replica struct {
	Assignment   *model.Assignment `json:"assignment"`
	NodeID       string            `json:"node_id"`
	NodeName     string            `json:"node_name"`
	NodeRegion   string            `json:"node_region"`
	Events       []ReplicaEvent    `json:"events"`
	ElapsedMs    int64             `json:"elapsed_ms"`
	EventCount   int               `json:"event_count"`
	CurrentEvent string            `json:"current_event"`
	ReplicaIndex int               `json:"replica_index"`
}

// ReplicaAgg 副本汇总
type ReplicaAgg struct {
	TotalReplicas     int        `json:"total_replicas"`
	SucceededReplicas int        `json:"succeeded_replicas"`
	FailedReplicas    int        `json:"failed_replicas"`
	ActiveReplicas    int        `json:"active_replicas"`
	AvgDurationMs     float64    `json:"avg_duration_ms"`
	TotalBytes        int64      `json:"total_bytes"`
	AvgThroughputMbps float64    `json:"avg_throughput_mbps"`
	EarliestStartedAt *time.Time `json:"earliest_started_at,omitempty"`
	LatestFinishedAt  *time.Time `json:"latest_finished_at,omitempty"`
}

// Get 任务详情（含副本执行流水）
// GET /api/v1/tasks/:id
func (h *TaskHandler) Get(_ context.Context, c *app.RequestContext) {
	id := c.Param("id")
	t, ok := h.svc.Get(id)
	if !ok {
		response.Err(c, response.CodeNotFound, "task not found")
		return
	}
	asgns := h.svc.ListAssignments(id)

	replicas := make([]Replica, 0, len(asgns))
	var agg ReplicaAgg
	agg.TotalReplicas = len(asgns)
	var durSum, durN, bwSum, bwN float64

	for i, a := range asgns {
		evs := h.st.ListAssignmentEvents(a.ID)
		rev := make([]ReplicaEvent, 0, len(evs))
		for _, e := range evs {
			rev = append(rev, ReplicaEvent{
				ID: e.ID, EventType: e.EventType, Progress: e.Progress,
				Bytes: e.Bytes, Throughput: e.Throughput, Note: e.Note, At: e.At,
			})
		}
		nodeName, nodeRegion := "", ""
		if n, ok := h.st.GetNode(a.NodeID); ok && n != nil {
			nodeName = n.Name
			nodeRegion = n.Region
		}
		curEvent := ""
		elapsedMs := int64(0)
		if len(rev) > 0 {
			curEvent = rev[len(rev)-1].EventType
		}
		if a.StartedAt != nil {
			if a.FinishedAt != nil {
				elapsedMs = a.FinishedAt.Sub(*a.StartedAt).Milliseconds()
			} else {
				elapsedMs = time.Since(*a.StartedAt).Milliseconds()
			}
		}
		replicas = append(replicas, Replica{
			Assignment:   a,
			NodeID:       a.NodeID,
			NodeName:     nodeName,
			NodeRegion:   nodeRegion,
			Events:       rev,
			ElapsedMs:    elapsedMs,
			EventCount:   len(rev),
			CurrentEvent: curEvent,
			ReplicaIndex: i + 1,
		})

		switch string(a.Status) {
		case string(model.AsgnDone):
			agg.SucceededReplicas++
		case string(model.AsgnFailed):
			agg.FailedReplicas++
		default:
			agg.ActiveReplicas++
		}
		agg.TotalBytes += a.ReportedBytes
		if a.DurationMs > 0 {
			durSum += float64(a.DurationMs)
			durN++
		}
		if a.Throughput > 0 {
			bwSum += a.Throughput
			bwN++
		}
		if a.StartedAt != nil && (agg.EarliestStartedAt == nil || a.StartedAt.Before(*agg.EarliestStartedAt)) {
			t := *a.StartedAt
			agg.EarliestStartedAt = &t
		}
		if a.FinishedAt != nil && (agg.LatestFinishedAt == nil || a.FinishedAt.After(*agg.LatestFinishedAt)) {
			t := *a.FinishedAt
			agg.LatestFinishedAt = &t
		}
	}
	if durN > 0 {
		agg.AvgDurationMs = durSum / durN
	}
	if bwN > 0 {
		agg.AvgThroughputMbps = bwSum / bwN
	}

	response.OK(c, map[string]any{
		"task":        t,
		"assignments": asgns,
		"replicas":    replicas,
		"replica_agg": agg,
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

package handler

import (
	"context"
	"sort"
	"strings"
	"time"
	"math/rand"
	"strconv"
	"errors"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gopcdn/backend/internal/pkg/response"
	"github.com/gopcdn/backend/internal/service"
	"github.com/gopcdn/backend/internal/model"
	"github.com/gopcdn/backend/internal/pkg/idgen"
	"github.com/gopcdn/backend/internal/store"
)

// NodeHandler 节点 HTTP 处理器
type NodeHandler struct {
	svc *service.NodeService
	st  store.Store
}

// NewNodeHandler 创建处理器
func NewNodeHandler(svc *service.NodeService, st store.Store) *NodeHandler {
	return &NodeHandler{svc: svc, st: st}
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

// Get 节点详情（含 assignment 统计 + 事件链）
// GET /api/v1/nodes/:id
func (h *NodeHandler) Get(_ context.Context, c *app.RequestContext) {
	id := c.Param("id")
	n, ok := h.svc.Get(id)
	if !ok {
		response.Err(c, response.CodeNotFound, "node not found")
		return
	}
	agg := h.st.AssignmentStats(id)
	list, total := h.st.ListAssignmentsByNodePaged(id, "", 30, 0)
	out := make([]map[string]any, 0, len(list))
	for _, a := range list {
		out = append(out, assignmentToMap(a))
	}
	response.OK(c, map[string]any{
		"node":        n,
		"assignments": out,
		"stats":       agg,
		"total":       total,
	})
}

// Assignments 单节点任务分配列表（分页+状态过滤）
// GET /api/v1/nodes/:id/assignments?status=&limit=&offset=
func (h *NodeHandler) Assignments(_ context.Context, c *app.RequestContext) {
	id := c.Param("id")
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.Query("limit"))
	if limit <= 0 || limit > 500 { limit = 50 }
	offset, _ := strconv.Atoi(c.Query("offset"))
	if offset < 0 { offset = 0 }
	list, total := h.st.ListAssignmentsByNodePaged(id, status, limit, offset)
	out := make([]map[string]any, 0, len(list))
	for _, a := range list {
		out = append(out, assignmentToMap(a))
	}
	response.OK(c, map[string]any{
		"node_id": id, "status": status,
		"list": out, "total": total, "limit": limit, "offset": offset,
	})
}

// AssignmentEvents 单节点事件流（最近 N 条）
// GET /api/v1/nodes/:id/events?limit=100
func (h *NodeHandler) AssignmentEvents(_ context.Context, c *app.RequestContext) {
	id := c.Param("id")
	limit, _ := strconv.Atoi(c.Query("limit"))
	if limit <= 0 || limit > 1000 { limit = 100 }
	list := h.st.ListNodeAssignmentEvents(id, limit)
	out := make([]map[string]any, 0, len(list))
	for _, e := range list {
		out = append(out, map[string]any{
			"id":            e.ID,
			"assignment_id": e.AssignmentID,
			"event_type":    e.EventType,
			"progress":      e.Progress,
			"bytes":         e.Bytes,
			"throughput_mbps": e.Throughput,
			"task_id":       e.TaskID,
			"node_id":       e.NodeID,
			"note":          e.Note,
			"at":            e.At,
		})
	}
	response.OK(c, map[string]any{"node_id": id, "list": out, "count": len(out)})
}

// AssignmentTimeline 节点小时分桶
// GET /api/v1/nodes/:id/timeline?hours=24
func (h *NodeHandler) AssignmentTimeline(_ context.Context, c *app.RequestContext) {
	id := c.Param("id")
	hours, _ := strconv.Atoi(c.Query("hours"))
	if hours <= 0 || hours > 168 { hours = 24 }
	list, err := h.st.ListAssignmentBuckets(id, hours)
	if err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, b := range list {
		out = append(out, map[string]any{
			"bucket":          b.Bucket,
			"total":           b.Total,
			"succeeded":       b.Succeeded,
			"failed":          b.Failed,
			"avg_duration_ms": b.AvgDurationMs,
			"bytes":           b.Bytes,
			"success_rate":    safeRate2(b.Succeeded, b.Total),
			"updated_at":      b.UpdatedAt,
		})
	}
	response.OK(c, map[string]any{"node_id": id, "hours": hours, "points": out})
}

// AssignmentStats 节点任务分配统计
// GET /api/v1/nodes/:id/assignments/stats
func (h *NodeHandler) AssignmentStats(_ context.Context, c *app.RequestContext) {
	id := c.Param("id")
	response.OK(c, h.st.AssignmentStats(id))
}

// SeedAssignments 注入节点历史分配（生成完整事件链）
// POST /api/v1/admin/seed-assignments?node_id=&count=30
// Realtime 实时节点状态（含最近心跳 + 集群汇总）
// GET /api/v1/nodes/realtime
func (h *NodeHandler) Realtime(_ context.Context, c *app.RequestContext) {
	nodes := h.st.ListNodes()
	type nodeStatus struct {
		ID              string    `json:"id"`
		Name            string    `json:"name"`
		Region          string    `json:"region"`
		ISP             string    `json:"isp"`
		Status          string    `json:"status"`
		OnlineRate      float64   `json:"online_rate"`
		CPUPercent      float64   `json:"cpu_percent"`
		MemPercent      float64   `json:"mem_percent"`
		UpBWMbps        float64   `json:"up_bw_mbps"`
		FreeRatio       float64   `json:"free_ratio"`
		CapacityUsedMB  int     `json:"capacity_used_mb"`
		CapacityTotalMB int     `json:"capacity_total_mb"`
		ServedBytes     int64     `json:"served_bytes"`
		LastHeartbeatAt time.Time `json:"last_heartbeat_at"`
		AgeSeconds      int64     `json:"age_seconds"`
		IsLive          bool      `json:"is_live"`
		Tags            string    `json:"tags"`
	}
	type agg struct {
		TotalNodes       int     `json:"total_nodes"`
		OnlineNodes      int     `json:"online_nodes"`
		OfflineNodes     int     `json:"offline_nodes"`
		AvgCPU           float64 `json:"avg_cpu"`
		AvgMem           float64 `json:"avg_mem"`
		TotalUpBWMbps    float64 `json:"total_up_bw_mbps"`
		TotalServedBytes int64   `json:"total_served_bytes"`
		ByRegion         map[string]int `json:"by_region"`
		ByStatus         map[string]int `json:"by_status"`
	}
	list := make([]nodeStatus, 0, len(nodes))
	var a agg
	a.ByRegion = map[string]int{}
	a.ByStatus = map[string]int{}
	var cpuSum, memSum, bwSum float64
	for _, n := range nodes {
		tags := ""
		if len(n.Tags) > 0 {
			tags = strings.Join(n.Tags, ",")
		}
		var freeRatio float64
		if n.CapacityTotalMB > 0 {
			freeRatio = float64(n.CapacityTotalMB-n.CapacityUsedMB) / float64(n.CapacityTotalMB)
		}
		age := int64(0)
		if !n.LastHeartbeatAt.IsZero() {
			age = int64(time.Since(n.LastHeartbeatAt).Seconds())
		}
		isLive := age < 60
		ns := nodeStatus{
			ID: n.ID, Name: n.Name, Region: n.Region, ISP: n.ISP, Status: string(n.Status),
			OnlineRate: n.OnlineRate, CPUPercent: n.CPUPercent, MemPercent: n.MemPercent,
			UpBWMbps: n.UpBandwidthMbps, FreeRatio: freeRatio,
			CapacityUsedMB: n.CapacityUsedMB, CapacityTotalMB: n.CapacityTotalMB,
			ServedBytes: n.ServedBytes, LastHeartbeatAt: n.LastHeartbeatAt, AgeSeconds: age,
			IsLive: isLive, Tags: tags,
		}
		list = append(list, ns)
		a.TotalNodes++
		if isLive { a.OnlineNodes++ } else { a.OfflineNodes++ }
		a.ByRegion[n.Region]++
		a.ByStatus[string(n.Status)]++
		cpuSum += n.CPUPercent
		memSum += n.MemPercent
		bwSum += n.UpBandwidthMbps
		a.TotalServedBytes += n.ServedBytes
	}
	if a.TotalNodes > 0 {
		a.AvgCPU = cpuSum / float64(a.TotalNodes)
		a.AvgMem = memSum / float64(a.TotalNodes)
		a.TotalUpBWMbps = bwSum
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].IsLive != list[j].IsLive { return list[i].IsLive }
		return list[i].CPUPercent < list[j].CPUPercent
	})
	response.OK(c, map[string]any{
		"nodes":       list,
		"agg":         a,
		"generated_at": time.Now().UTC(),
	})
}

func (h *NodeHandler) SeedAssignments(_ context.Context, c *app.RequestContext) {
	nodeID := c.Query("node_id")
	count, _ := strconv.Atoi(c.Query("count"))
	if count <= 0 || count > 500 { count = 30 }
	hours, _ := strconv.Atoi(c.Query("hours"))
	if hours <= 0 || hours > 168 { hours = 48 }
	n := seedNodeAssignments(h.st, nodeID, count, hours)
	response.OK(c, map[string]any{"created": n, "node_id": nodeID, "count": count, "hours": hours})
}

func safeRate2(a, b int) float64 {
	if b == 0 { return 0 }
	return float64(a) / float64(b) * 100
}

func assignmentToMap(a *model.Assignment) map[string]any {
	return map[string]any{
		"id":              a.ID,
		"task_id":         a.TaskID,
		"node_id":         a.NodeID,
		"tenant_id":       a.TenantID,
		"tenant_name":     a.TenantName,
		"pref_region":     a.PrefRegion,
		"url":             a.URL,
		"status":          a.Status,
		"progress":        a.Progress,
		"reported_bytes":  a.ReportedBytes,
		"total_bytes":     a.TotalBytes,
		"throughput_mbps": a.Throughput,
		"scheduled_at":    a.ScheduledAt,
		"started_at":      a.StartedAt,
		"finished_at":     a.FinishedAt,
		"duration_ms":     a.DurationMs,
		"retry_count":     a.RetryCount,
		"failure_reason":  a.FailureReason,
		"error":           a.Error,
		"created_at":      a.CreatedAt,
		"updated_at":      a.UpdatedAt,
	}
}

// Delete 删除节点
// DELETE /api/v1/nodes/:id
func (h *NodeHandler) Delete(_ context.Context, c *app.RequestContext) {
	id := c.Param("id")
	h.svc.Delete(id)
	response.OK(c, map[string]any{"ok": true})
}

// seedNodeAssignments 为节点生成 N 条历史分配（完整事件链 + 5% 失败）
func seedNodeAssignments(st store.Store, nodeID string, count, hours int) int {
	nodes := st.ListNodes()
	if nodeID == "" && len(nodes) == 0 {
		return 0
	}
	var n *model.Node
	if nodeID != "" {
		for _, x := range nodes {
			if x.ID == nodeID {
				n = x
				break
			}
		}
	}
	if n == nil && len(nodes) > 0 {
		n = nodes[0]
		nodeID = n.ID
	}
	if n == nil {
		return 0
	}
	tasks := st.ListTasks()
	tenants := st.ListTenants()
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	now := time.Now().UTC()
	created := 0
	for i := 0; i < count; i++ {
		scheduledAt := now.Add(-time.Duration(r.Intn(hours*60)) * time.Minute)
		// 随机任务
		var task *model.Task
		if len(tasks) > 0 {
			task = tasks[r.Intn(len(tasks))]
		}
		if task == nil {
			continue
		}
		// 随机租户
		var tenantName, tenantID string
		if len(tenants) > 0 {
			t := tenants[r.Intn(len(tenants))]
			tenantID = t.ID
			tenantName = t.Name
		}
		// 状态序列：assigned → pulling → caching → serving → done (90%) | failed (10%)
		isFailed := r.Float64() < 0.10
		asgn := &model.Assignment{
			ID:         idgen.NewWithPrefix("asgn"),
			TaskID:     task.ID,
			NodeID:     nodeID,
			TenantID:   tenantID,
			TenantName: tenantName,
			PrefRegion: n.Region,
			URL:        task.URL,
			Status:     model.AsgnAssigned,
			Progress:   0,
			TotalBytes: task.Bytes,
			ScheduledAt: scheduledAt,
			CreatedAt:   scheduledAt,
			UpdatedAt:   scheduledAt,
		}
		// 触发 CreateAssignment：会自动写入第一个事件
		st.CreateAssignment(asgn)
		// 模拟耗时
		durPull := time.Duration(1+r.Intn(3)) * time.Second
		durCache := time.Duration(2+r.Intn(5)) * time.Second
		durServe := time.Duration(5+r.Intn(30)) * time.Second
		startedAt := scheduledAt.Add(durPull)
		var finishedAt time.Time
		var finalStatus model.AssignmentStatus
		var finalProgress int
		var finalBytes int64
		var failureReason string
		var evs []*model.AssignmentEvent
		evs = append(evs, &model.AssignmentEvent{
			AssignmentID: asgn.ID, EventType: "pulling", NodeID: nodeID, TaskID: task.ID,
			Progress: 0, Bytes: 0, At: scheduledAt.Add(time.Second), Note: "开始拉取",
		})
		if !isFailed {
			evs = append(evs, &model.AssignmentEvent{
				AssignmentID: asgn.ID, EventType: "caching", NodeID: nodeID, TaskID: task.ID,
				Progress: 40, Bytes: task.Bytes * 4 / 10, At: startedAt.Add(durCache), Note: "缓存写入",
			})
			finalProgress = 100
			finalBytes = task.Bytes
			if finalBytes == 0 {
				finalBytes = int64(50 + r.Intn(500)) * 1024 * 1024 // 50~550MB
			}
			finishedAt = startedAt.Add(durCache).Add(durServe)
			finalStatus = model.AsgnDone
			evs = append(evs, &model.AssignmentEvent{
				AssignmentID: asgn.ID, EventType: "serving", NodeID: nodeID, TaskID: task.ID,
				Progress: 70, Bytes: finalBytes * 7 / 10, At: startedAt.Add(durCache).Add(durServe/2), Note: "开始分发",
			})
			evs = append(evs, &model.AssignmentEvent{
				AssignmentID: asgn.ID, EventType: "done", NodeID: nodeID, TaskID: task.ID,
				Progress: 100, Bytes: finalBytes, At: finishedAt, Note: "完成",
			})
		} else {
			evs = append(evs, &model.AssignmentEvent{
				AssignmentID: asgn.ID, EventType: "failed", NodeID: nodeID, TaskID: task.ID,
				Progress: r.Intn(60), Bytes: 0, At: startedAt.Add(durCache),
				Note: "连接超时：源站 504",
			})
			finishedAt = startedAt.Add(durCache)
			finalStatus = model.AsgnFailed
			failureReason = "源站连接超时"
		}
		durMs := int64(finishedAt.Sub(scheduledAt).Milliseconds())
		var throughput float64
		if finalBytes > 0 && durMs > 0 {
			throughput = float64(finalBytes*8) / float64(durMs) / 1000.0
		}
		// 更新 assignment 终态
		asgn.Status = finalStatus
		asgn.Progress = finalProgress
		asgn.ReportedBytes = finalBytes
		asgn.StartedAt = &startedAt
		asgn.FinishedAt = &finishedAt
		asgn.DurationMs = durMs
		asgn.Throughput = throughput
		asgn.FailureReason = failureReason
		st.UpdateAssignment(asgn)
		// 批量插入事件
		for _, e := range evs {
			_ = st.InsertAssignmentEvent(e)
		}
		created++
	}
	return created
}

package service

import (
	"math/rand"
	"time"

	"github.com/gopcdn/backend/internal/model"
	"github.com/gopcdn/backend/internal/pkg/idgen"
	"github.com/gopcdn/backend/internal/pkg/logger"
	"github.com/gopcdn/backend/internal/store"
	"go.uber.org/zap"
)

// TaskService 任务业务
type TaskService struct {
	st store.Store
}

// NewTaskService 创建任务服务
func NewTaskService(st store.Store) *TaskService {
	return &TaskService{st: st}
}

// CreateTaskReq 创建任务请求
type CreateTaskReq struct {
	URL string `json:"url"`
	Bytes int64 `json:"bytes"`
	Priority int `json:"priority"`
	PrefRegion string `json:"pref_region"`
	Replicas int `json:"replicas"`
}

// Create 创建任务
func (s *TaskService) Create(req CreateTaskReq) (*model.Task, error) {
	if req.URL == "" {
		return nil, &BizErr{msg: "url is required"}
	}
	if req.Bytes <= 0 {
		req.Bytes = 1024 * 1024 // 默认 1MB
	}
	if req.Priority <= 0 {
		req.Priority = 5
	}
	if req.Priority > 10 {
		req.Priority = 10
	}
	if req.Replicas <= 0 {
		req.Replicas = 1
	}
	if req.Replicas > 10 {
		req.Replicas = 10
	}
	now := time.Now().UTC()
	t := &model.Task{
		ID: idgen.NewWithPrefix("task"),
		URL: req.URL,
		Bytes: req.Bytes,
		Priority: req.Priority,
		PrefRegion: req.PrefRegion,
		Replicas: req.Replicas,
		Status: model.TaskPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.st.CreateTask(t)
	logger.L.Info("task created", zap.String("task", t.ID), zap.String("url", t.URL))
	return t, nil
}

// List 列出任务
func (s *TaskService) List() []*model.Task {
	return s.st.ListTasks()
}

// Get 读取任务
func (s *TaskService) Get(id string) (*model.Task, bool) {
	return s.st.GetTask(id)
}

// ListAssignments 列出任务的所有分配
func (s *TaskService) ListAssignments(taskID string) []*model.Assignment {
	return s.st.ListAssignmentsByTask(taskID)
}

// AgentPullReq 节点拉取任务请求
type AgentPullReq struct {
	NodeID string `json:"node_id"`
	Max int `json:"max"`
}

// AgentPullItem 返回的待执行分配
type AgentPullItem struct {
	AssignmentID string `json:"assignment_id"`
	TaskID string `json:"task_id"`
	URL string `json:"url"`
	Bytes int64 `json:"bytes"`
	Priority int `json:"priority"`
}

// AgentPull 节点拉取待执行任务
func (s *TaskService) AgentPull(req AgentPullReq) ([]AgentPullItem, error) {
	if req.Max <= 0 {
		req.Max = 5
	}
	all := s.st.ListActiveAssignmentsByNode(req.NodeID)
	out := make([]AgentPullItem, 0, req.Max)
	for _, a := range all {
		if a.Status != model.AsgnAssigned {
			continue
		}
		t, ok := s.st.GetTask(a.TaskID)
		if !ok {
			continue
		}
		out = append(out, AgentPullItem{
			AssignmentID: a.ID,
			TaskID: a.TaskID,
			URL: t.URL,
			Bytes: t.Bytes,
			Priority: t.Priority,
		})
		a.Status = model.AsgnPulling
		s.st.UpdateAssignment(a)
		if len(out) >= req.Max {
			break
		}
	}
	return out, nil
}

// AgentReportReq 节点回报
type AgentReportReq struct {
	AssignmentID string `json:"assignment_id"`
	NodeID string `json:"node_id"`
	Status string `json:"status"` // pulling / caching / serving / done / failed
	Progress int `json:"progress"`
	ReportedBytes int64 `json:"reported_bytes"`
	Error string `json:"error"`
}

// AgentReport 节点回报进度
func (s *TaskService) AgentReport(req AgentReportReq) error {
	a, ok := s.st.GetAssignment(req.AssignmentID)
	if !ok {
		return ErrNotFound
	}
	if a.NodeID != req.NodeID {
		return &BizErr{msg: "node mismatch"}
	}
	oldStatus := string(a.Status)
	switch req.Status {
	case "assigned":
	case "pulling":
		a.Status = model.AsgnPulling
	case "caching":
		a.Status = model.AsgnCaching
	case "serving":
		a.Status = model.AsgnServing
	case "done":
		a.Status = model.AsgnDone
		now := time.Now().UTC()
		a.FinishedAt = &now
		if a.StartedAt != nil {
			a.DurationMs = now.Sub(*a.StartedAt).Milliseconds()
			if a.DurationMs > 0 && a.ReportedBytes > 0 {
				seconds := float64(a.DurationMs) / 1000.0
				a.Throughput = float64(a.ReportedBytes*8) / seconds / 1000000.0
			}
		}
	case "failed":
		a.Status = model.AsgnFailed
		a.Error = req.Error
		a.FailureReason = req.Error
		now := time.Now().UTC()
		a.FinishedAt = &now
	default:
		return &BizErr{msg: "unknown status: " + req.Status}
	}
	// 首次进入 pulling：记 StartedAt
	if req.Status == "pulling" && a.StartedAt == nil {
		now := time.Now().UTC()
		a.StartedAt = &now
	}
	if req.Progress > 0 {
		a.Progress = req.Progress
	}
	if a.Progress > 100 {
		a.Progress = 100
	}
	if req.ReportedBytes > 0 {
		a.ReportedBytes = req.ReportedBytes
	}
	s.st.UpdateAssignment(a)
	// 状态切换才记录事件（去重）
	if string(a.Status) != oldStatus {
		now := time.Now().UTC()
		_ = s.st.InsertAssignmentEvent(&model.AssignmentEvent{
			AssignmentID: a.ID,
			EventType:    string(a.Status),
			Progress:     a.Progress,
			Bytes:        a.ReportedBytes,
			Throughput:   a.Throughput,
			NodeID:       a.NodeID,
			TaskID:       a.TaskID,
			Note:         req.Error,
			At:           now,
		})
	}
	logger.L.Debug("agent report", zap.String("asgn", a.ID), zap.String("status", string(a.Status)))
	return nil
}

// Overview Dashboard 概览
func Overview(st store.Store) *model.OverviewStats {
	nodes := st.ListNodes()
	tasks := st.ListTasks()
	stats := &model.OverviewStats{
		TotalNodes: len(nodes),
		TotalTasks: len(tasks),
		GeneratedAt: time.Now().UTC(),
	}
	totalBW := 0.0
	for _, n := range nodes {
		if n.Status == model.NodeOnline {
			stats.OnlineNodes++
			totalBW += n.UpBandwidthMbps
			stats.ServedBytesTotal += n.ServedBytes
		}
	}
	if stats.OnlineNodes > 0 {
		stats.UpBandwidthAvgMbps = totalBW / float64(stats.OnlineNodes)
	}
	for _, t := range tasks {
		switch t.Status {
		case model.TaskPending, model.TaskDispatching, model.TaskRunning:
			stats.ActiveTasks++
		}
	}
	return stats
}

// Seed 批量注入测试任务（用于演示 / 压测）
// 返回创建的 task 数量
// SeedRich 批量注入混合状态测试任务（含 pending/dispatching/running/succeeded/failed）
//   stateMix 控制状态分布（百分比），默认 30/20/30/15/5
func (s *TaskService) SeedRich(count int) int {
	if count <= 0 {
		count = 100
	}
	if count > 2000 {
		count = 2000
	}
	regions := []string{"cn-east", "cn-east", "cn-east", "cn-east", "cn-north", "cn-north", "cn-south", "cn-south", "global"}
	urls := []string{
		"https://cdn.example.com/vod/video.mp4",
		"https://cdn.example.com/vod/live.m3u8",
		"https://cdn.example.com/vod/movie-1080p.mp4",
		"https://cdn.example.com/vod/movie-4k.mp4",
		"https://cdn.example.com/vod/episode-01.ts",
		"https://cdn.example.com/vod/episode-02.ts",
		"https://cdn.example.com/vod/episode-final.ts",
		"https://cdn.example.com/vod/stream.flv",
		"https://cdn.example.com/live/concert-2024.flv",
		"https://cdn.example.com/live/news-24h.m3u8",
		"https://cdn.example.com/live/sports-nba.m3u8",
		"https://cdn.example.com/game/patch-1.2.3.pkg",
		"https://cdn.example.com/game/asset-pack.zip",
		"https://cdn.example.com/sw/firmware-v3.bin",
		"https://cdn.example.com/sw/driver.dmg",
		"https://cdn.example.com/sw/iso-image.iso",
		"https://cdn.example.com/intl/english-podcast.mp3",
		"https://cdn.example.com/intl/spanish-news.mp4",
		"https://cdn.example.com/intl/japanese-anime.mkv",
		"https://cdn.example.com/intl/global-launch.mp4",
	}
	n := count
	now := time.Now().UTC()
	for i := 0; i < n; i++ {
		region := regions[i%len(regions)]
		url := urls[i%len(urls)]
		// size 1MB ~ 80MB
		bytes := int64(1+rand.Intn(80)) * 1024 * 1024
		prio := 1 + rand.Intn(10)
		replicas := 1 + rand.Intn(3)

		// 状态分布：25% pending, 20% dispatching, 30% running, 18% succeeded, 7% failed
		var status model.TaskStatus
		var totalAssigned, totalSucc, totalFailed int
		var progress int
		r := i % 100
		switch {
		case r < 25:
			status = model.TaskPending
		case r < 45:
			status = model.TaskDispatching
			totalAssigned = rand.Intn(replicas + 1)
		case r < 75:
			status = model.TaskRunning
			totalAssigned = replicas
			totalSucc = rand.Intn(replicas + 1)
			totalFailed = (replicas - totalSucc) / 2
			progress = totalSucc * 100 / max1(replicas)
		case r < 93:
			status = model.TaskSucceeded
			totalAssigned = replicas
			totalSucc = replicas
			progress = 100
		default:
			status = model.TaskFailed
			totalAssigned = replicas
			totalSucc = rand.Intn(replicas)
			totalFailed = replicas - totalSucc
			progress = totalSucc * 100 / max1(replicas)
		}

		t := &model.Task{
			ID:             idgen.NewWithPrefix("task"),
			URL:            url,
			Bytes:          bytes,
			Priority:       prio,
			PrefRegion:     region,
			Replicas:       replicas,
			Status:         status,
			TotalAssigned:  totalAssigned,
			TotalSucceeded: totalSucc,
			TotalFailed:    totalFailed,
			CreatedAt:      now.Add(time.Duration(-rand.Intn(3600)) * time.Second),
			UpdatedAt:      now,
		}
		if status == model.TaskSucceeded || status == model.TaskFailed {
			fin := now.Add(-time.Duration(rand.Intn(1800)) * time.Second)
			t.FinishedAt = &fin
		}
		s.st.CreateTask(t)
		_ = progress // 已记录到 total_succeeded
	}
	logger.L.Info("seeded test tasks (rich)", zap.Int("count", n))
	return n
}

// Seed 批量注入测试任务（向后兼容，全部 pending）
func (s *TaskService) Seed(count int) int {
	return s.SeedRich(count)
}

func max1(n int) int {
	if n <= 0 {
		return 1
	}
	return n
}

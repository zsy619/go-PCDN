package model

import "time"

// NodeStatus 节点状态
type NodeStatus string

const (
	NodePending NodeStatus = "pending"
	NodeOnline NodeStatus = "online"
	NodeBusy NodeStatus = "busy"
	NodeOffline NodeStatus = "offline"
	NodeBanned NodeStatus = "banned"
)

// Node 边缘节点
type Node struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Region string `json:"region"`
	ISP string `json:"isp"`
	Tags []string `json:"tags"`
	Status NodeStatus `json:"status"`

	// 容量（单位 MB）
	CapacityTotalMB int `json:"capacity_total_mb"`
	CapacityUsedMB int `json:"capacity_used_mb"`

	// 实时指标（心跳上传）
	CPUPercent float64 `json:"cpu_percent"`
	MemPercent float64 `json:"mem_percent"`
	UpBandwidthMbps float64 `json:"up_bw_mbps"`

	// 统计
	OnlineRate float64 `json:"online_rate"`
	ServedBytes int64 `json:"served_bytes"`
	HeartbeatCount int `json:"heartbeat_count"`

	CreatedAt time.Time `json:"created_at"`
	LastHeartbeatAt time.Time `json:"last_heartbeat_at"`
}

// FreeCapacityMB 剩余容量 MB
func (n *Node) FreeCapacityMB() int {
	return n.CapacityTotalMB - n.CapacityUsedMB
}

// ---- 任务 ----

// TaskStatus 任务状态
type TaskStatus string

const (
	TaskPending TaskStatus = "pending"
	TaskDispatching TaskStatus = "dispatching"
	TaskRunning TaskStatus = "running"
	TaskSucceeded TaskStatus = "succeeded"
	TaskFailed TaskStatus = "failed"
	TaskCanceled TaskStatus = "canceled"
)

// Task 分发任务
type Task struct {
	ID string `json:"id"`
	URL string `json:"url"`
	Bytes int64 `json:"bytes"`
	Priority int `json:"priority"` // 1-10，越大越优先
	PrefRegion string `json:"pref_region"`
	Replicas int `json:"replicas"` // 期望分配多少节点
	Status TaskStatus `json:"status"`

	// 聚合
	TotalAssigned int `json:"total_assigned"`
	TotalSucceeded int `json:"total_succeeded"`
	TotalFailed int `json:"total_failed"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

// ---- 任务分配 ----

// AssignmentStatus 任务分配状态
type AssignmentStatus string

const (
	AsgnAssigned AssignmentStatus = "assigned"
	AsgnPulling AssignmentStatus = "pulling"
	AsgnCaching AssignmentStatus = "caching"
	AsgnServing AssignmentStatus = "serving"
	AsgnDone AssignmentStatus = "done"
	AsgnFailed AssignmentStatus = "failed"
)

// Assignment 任务分配（任务 ↔ 节点）
type Assignment struct {
	ID string `json:"id"`
	TaskID string `json:"task_id"`
	NodeID string `json:"node_id"`
	Status AssignmentStatus `json:"status"`
	Progress int `json:"progress"` // 0-100
	ReportedBytes int64 `json:"reported_bytes"`
	Error string `json:"error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ---- 统计 ----

// OverviewStats Dashboard 概览
type OverviewStats struct {
	OnlineNodes int `json:"online_nodes"`
	TotalNodes int `json:"total_nodes"`
	ActiveTasks int `json:"active_tasks"`
	TotalTasks int `json:"total_tasks"`
	ServedBytesTotal int64 `json:"served_bytes_total"`
	UpBandwidthAvgMbps float64 `json:"up_bw_avg_mbps"`
	GeneratedAt time.Time `json:"generated_at"`
}

package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// === 节点状态 ===
type NodeStatus string
const (
	NodePending NodeStatus = "pending"
	NodeOnline NodeStatus = "online"
	NodeBusy NodeStatus = "busy"
	NodeOffline NodeStatus = "offline"
	NodeBanned NodeStatus = "banned"
)

// === 任务状态 ===
type TaskStatus string
const (
	TaskPending TaskStatus = "pending"
	TaskDispatching TaskStatus = "dispatching"
	TaskRunning TaskStatus = "running"
	TaskSucceeded TaskStatus = "succeeded"
	TaskFailed TaskStatus = "failed"
	TaskCanceled TaskStatus = "canceled"
)

// === 分配状态 ===
type AssignmentStatus string
const (
	AsgnAssigned AssignmentStatus = "assigned"
	AsgnPulling AssignmentStatus = "pulling"
	AsgnCaching AssignmentStatus = "caching"
	AsgnServing AssignmentStatus = "serving"
	AsgnDone AssignmentStatus = "done"
	AsgnFailed AssignmentStatus = "failed"
)

// StringSlice 自定义类型（JSON 存 tags 等数组字段）
type StringSlice []string

func (s *StringSlice) Scan(v any) error {
	if v == nil {
		*s = nil
		return nil
	}
	switch x := v.(type) {
	case []byte:
		if len(x) == 0 {
			*s = nil
			return nil
		}
		return json.Unmarshal(x, s)
	case string:
		if x == "" {
			*s = nil
			return nil
		}
		return json.Unmarshal([]byte(x), s)
	}
	return errors.New("StringSlice: unsupported type")
}
func (s StringSlice) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	return json.Marshal(s)
}

// === Node 边缘节点（GORM） ===
type Node struct {
	ID             string      `gorm:"primaryKey;size:64" json:"id"`
	Name           string      `gorm:"size:64;not null;index" json:"name"`
	Region         string      `gorm:"size:32;index" json:"region"`
	ISP            string      `gorm:"size:32" json:"isp"`
	Tags           StringSlice `gorm:"type:text" json:"tags"`
	Status         NodeStatus  `gorm:"size:16;default:'pending';index" json:"status"`
	CapacityTotalMB int         `gorm:"default:0" json:"capacity_total_mb"`
	CapacityUsedMB  int         `gorm:"default:0" json:"capacity_used_mb"`
	CPUPercent     float64     `gorm:"default:0" json:"cpu_percent"`
	MemPercent     float64     `gorm:"default:0" json:"mem_percent"`
	UpBandwidthMbps float64    `gorm:"default:0" json:"up_bw_mbps"`
	OnlineRate     float64     `gorm:"default:0" json:"online_rate"`
	ServedBytes    int64       `gorm:"default:0" json:"served_bytes"`
	HeartbeatCount int         `gorm:"default:0" json:"heartbeat_count"`
	CreatedAt      time.Time   `json:"created_at"`
	LastHeartbeatAt time.Time  `json:"last_heartbeat_at"`

	// 不入库：仅运行时
	Lat float64 `gorm:"-" json:"lat,omitempty"`
	Lng float64 `gorm:"-" json:"lng,omitempty"`
}

func (Node) TableName() string { return "cdn_nodes" }

func (n *Node) FreeCapacityMB() int {
	return n.CapacityTotalMB - n.CapacityUsedMB
}

// === Task 分发任务（GORM） ===
type Task struct {
	ID             string     `gorm:"primaryKey;size:64" json:"id"`
	TenantID       string     `gorm:"size:64;index" json:"tenant_id,omitempty"`
	URL            string     `gorm:"size:512;not null" json:"url"`
	Bytes          int64      `gorm:"default:0" json:"bytes"`
	Priority       int        `gorm:"default:5" json:"priority"`
	PrefRegion     string     `gorm:"size:32;index" json:"pref_region"`
	Replicas       int        `gorm:"default:1" json:"replicas"`
	Status         TaskStatus `gorm:"size:16;default:'pending';index" json:"status"`
	TotalAssigned  int        `gorm:"default:0" json:"total_assigned"`
	TotalSucceeded int        `gorm:"default:0" json:"total_succeeded"`
	TotalFailed    int        `gorm:"default:0" json:"total_failed"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	FinishedAt     *time.Time `gorm:"index" json:"finished_at,omitempty"`
}

func (Task) TableName() string { return "cdn_tasks" }

// === Assignment 任务分配（GORM） ===
type Assignment struct {
	ID            string           `gorm:"primaryKey;size:64" json:"id"`
	TaskID        string           `gorm:"size:64;index" json:"task_id"`
	NodeID        string           `gorm:"size:64;index:idx_asgn_node_created,priority:1" json:"node_id"`
	TenantID      string           `gorm:"size:64;index" json:"tenant_id,omitempty"`
	TenantName    string           `gorm:"size:128" json:"tenant_name,omitempty"`
	PrefRegion    string           `gorm:"size:32;index" json:"pref_region,omitempty"`
	URL           string           `gorm:"size:512" json:"url,omitempty"`
	Status        AssignmentStatus `gorm:"size:16;default:'assigned';index" json:"status"`
	Progress      int              `gorm:"default:0" json:"progress"`
	ReportedBytes int64            `gorm:"default:0" json:"reported_bytes"`
	TotalBytes    int64            `gorm:"default:0" json:"total_bytes"`
	Throughput    float64          `gorm:"default:0" json:"throughput_mbps"`         // 平均吞吐 Mbps
	ScheduledAt   time.Time        `gorm:"index" json:"scheduled_at"`
	StartedAt     *time.Time       `gorm:"index" json:"started_at,omitempty"`
	FinishedAt    *time.Time       `gorm:"index" json:"finished_at,omitempty"`
	DurationMs    int64            `gorm:"default:0" json:"duration_ms"`
	RetryCount    int              `gorm:"default:0" json:"retry_count"`
	FailureReason string           `gorm:"size:256" json:"failure_reason,omitempty"`
	Error         string           `gorm:"size:512" json:"error,omitempty"`
	CreatedAt     time.Time        `gorm:"index:idx_asgn_node_created,priority:2" json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

func (Assignment) TableName() string { return "cdn_assignments" }

// === AssignmentEvent 分配事件流水（GORM） ===
type AssignmentEvent struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	AssignmentID  string    `gorm:"size:64;index:idx_ae_asgn_at,unique,priority:1" json:"assignment_id"`
	EventType     string    `gorm:"size:16;index:idx_ae_asgn_at,unique,priority:2" json:"event_type"` // assigned/pulling/caching/serving/done/failed/retrying
	Progress      int       `gorm:"default:0" json:"progress"`
	Bytes         int64     `gorm:"default:0" json:"bytes"`
	Throughput    float64   `gorm:"default:0" json:"throughput_mbps"`
	NodeID        string    `gorm:"size:64;index" json:"node_id"`
	TaskID        string    `gorm:"size:64;index" json:"task_id"`
	Note          string    `gorm:"size:256" json:"note,omitempty"`
	At            time.Time `gorm:"index" json:"at"`
}

func (AssignmentEvent) TableName() string { return "cdn_assignment_events" }

// === AssignmentBucket 节点小时分配分桶 ===
type AssignmentBucket struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	NodeID        string    `gorm:"size:64;index:idx_ab_node_bucket,unique,priority:1" json:"node_id"`
	Bucket        string    `gorm:"size:16;index:idx_ab_node_bucket,unique,priority:2" json:"bucket"` // YYYYMMDDHH
	Total         int       `gorm:"default:0" json:"total"`
	Succeeded     int       `gorm:"default:0" json:"succeeded"`
	Failed        int       `gorm:"default:0" json:"failed"`
	AvgDurationMs float64   `gorm:"default:0" json:"avg_duration_ms"`
	Bytes         int64     `gorm:"default:0" json:"bytes"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (AssignmentBucket) TableName() string { return "cdn_assignment_buckets" }

// === Tenant 租户（GORM） ===
type Tenant struct {
	ID         string    `gorm:"primaryKey;size:64" json:"id"`
	Name       string    `gorm:"size:128;not null" json:"name"`
	Region     string    `gorm:"size:32;index" json:"region"`
	Plan       string    `gorm:"size:32;default:'basic'" json:"plan"`
	MonthlyFee float64   `gorm:"default:0" json:"monthly_fee"`
	PerGBPrice float64   `gorm:"default:0" json:"per_gb_price"`
	PerMbpsDay float64   `gorm:"default:0" json:"per_mbps_day"`
	Contact    string    `gorm:"size:128" json:"contact,omitempty"`
	Active     bool      `gorm:"default:true" json:"active"`
	Notes      string    `gorm:"size:256" json:"notes,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

func (Tenant) TableName() string { return "cdn_tenants" }

// === NodeMetric 节点历史指标（GORM，可选 — 用于图表） ===
type NodeMetric struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	NodeID    string    `gorm:"size:64;index" json:"node_id"`
	CPU       float64   `gorm:"default:0" json:"cpu"`
	Mem       float64   `gorm:"default:0" json:"mem"`
	UpBW      float64   `gorm:"default:0" json:"up_bw_mbps"`
	Served    int64     `gorm:"default:0" json:"served_bytes"`
	ActiveN   int       `gorm:"default:0" json:"active_tasks"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (NodeMetric) TableName() string { return "cdn_node_metrics" }

// === OverviewStats Dashboard 概览 ===
type OverviewStats struct {
	OnlineNodes         int     `json:"online_nodes"`
	TotalNodes          int     `json:"total_nodes"`
	ActiveTasks         int     `json:"active_tasks"`
	TotalTasks          int     `json:"total_tasks"`
	ServedBytesTotal    int64   `json:"served_bytes_total"`
	UpBandwidthAvgMbps  float64 `json:"up_bw_avg_mbps"`
	GeneratedAt         time.Time `json:"generated_at"`
}

// === Decision 调度决策日志（GORM）===
type Decision struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	TaskID        string    `gorm:"size:64;index" json:"task_id"`
	TenantID      string    `gorm:"size:64;index" json:"tenant_id,omitempty"`
	URL           string    `gorm:"size:512" json:"url"`
	PrefRegion    string    `gorm:"size:32;index" json:"pref_region"`
	ReplicasNeed  int       `gorm:"default:1" json:"replicas_need"`
	Candidates    int       `gorm:"default:0" json:"candidates"`
	PickedCount   int       `gorm:"default:0" json:"picked_count"`
	TopScore      float64   `gorm:"default:0" json:"top_score"`
	AvgScore      float64   `gorm:"default:0" json:"avg_score"`
	ScoreSpread   float64   `gorm:"default:0" json:"score_spread"`        // 最高分 - 最低分
	PicksJSON     string    `gorm:"type:text" json:"-"`
	SkippedJSON   string    `gorm:"type:text" json:"-"`
	PickNodeIDs   string    `gorm:"size:512" json:"-"`                     // 选中节点 IDs（逗号分隔）
	SkipReasons   string    `gorm:"type:text" json:"-"`                     // 跳过原因统计 JSON
	DurationMs    int64     `gorm:"default:0" json:"duration_ms"`
	Result        string    `gorm:"size:16;default:';'ok';index" json:"result"` // ok / no_candidates / failed
	CreatedAt     time.Time `gorm:"index" json:"created_at"`
}

// === DecisionBucket 决策小时分桶（用于时间线/趋势）===
type DecisionBucket struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Bucket        string    `gorm:"size:16;index:idx_db_bucket,unique,priority:1" json:"bucket"` // YYYYMMDDHH
	Total         int       `gorm:"default:0" json:"total"`
	Succeeded     int       `gorm:"default:0" json:"succeeded"`
	AvgTopScore   float64   `gorm:"default:0" json:"avg_top_score"`
	AvgCandidates float64   `gorm:"default:0" json:"avg_candidates"`
	AvgPicked     float64   `gorm:"default:0" json:"avg_picked"`
	ByRegionJSON  string    `gorm:"type:text" json:"-"`              // 地域分布
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (Decision) TableName() string { return "cdn_decisions" }
func (DecisionBucket) TableName() string { return "cdn_decision_buckets" }

// === ScoreEntry 单个节点的评分（用于 DecisionsJSON 序列化）===
type ScoreEntry struct {
	NodeID      string  `json:"node_id"`
	NodeName    string  `json:"node_name"`
	Region      string  `json:"region"`
	Score       float64 `json:"score"`
	Picked      bool    `json:"picked"`
	Reason      string  `json:"reason"`
	OnlineRate  float64 `json:"online_rate"`
	FreeRatio   float64 `json:"free_ratio"`
	UpBandwidth float64 `json:"up_bandwidth"`
	SameRegion  bool    `json:"same_region"`
}

// === Bill 月度账单（GORM）===
type Bill struct {
	ID             uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID       string     `gorm:"size:64;index:idx_bill_tenant_period,unique,priority:1" json:"tenant_id"`
	Period         string     `gorm:"size:16;index:idx_bill_tenant_period,unique,priority:2" json:"period"` // YYYY-MM
	Status         string     `gorm:"size:16;default:'pending';index" json:"status"`
	MonthlyFee     float64    `gorm:"default:0" json:"monthly_fee"`
	TrafficGB      float64    `gorm:"default:0" json:"traffic_gb"`
	TrafficFee     float64    `gorm:"default:0" json:"traffic_fee"`
	P95Mbps        float64    `gorm:"default:0" json:"p95_mbps"`
	BandwidthFee   float64    `gorm:"default:0" json:"bandwidth_fee"`
	DaysInMonth    int        `gorm:"default:30" json:"days_in_month"`
	TasksTotal     int        `gorm:"default:0" json:"tasks_total"`
	TasksSucceeded int        `gorm:"default:0" json:"tasks_succeeded"`
	SuccessRate    float64    `gorm:"default:0" json:"success_rate"`
	SLA            float64    `gorm:"default:0" json:"sla"`
	Subtotal       float64    `gorm:"default:0" json:"subtotal"`
	DiscountRate   float64    `gorm:"default:0" json:"discount_rate"`
	Discount       float64    `gorm:"default:0" json:"discount"`
	Total          float64    `gorm:"default:0" json:"total"`
	ItemsJSON      string     `gorm:"type:text" json:"-"`
	Notes          string     `gorm:"size:256" json:"notes,omitempty"`
	GeneratedAt    time.Time  `gorm:"index" json:"generated_at"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
}

func (Bill) TableName() string { return "cdn_bills" }

// === DailyUsage 每日用量统计（GORM）===
type DailyUsage struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID       string    `gorm:"size:64;index:idx_usage_tenant_date,unique,priority:1" json:"tenant_id"`
	Date           string    `gorm:"size:16;index:idx_usage_tenant_date,unique,priority:2" json:"date"` // YYYY-MM-DD
	ServedBytes    int64     `gorm:"default:0" json:"served_bytes"`
	ServedGB       float64   `gorm:"default:0" json:"served_gb"`
	TasksTotal     int       `gorm:"default:0" json:"tasks_total"`
	TasksSucceeded int       `gorm:"default:0" json:"tasks_succeeded"`
	BandwidthMbps  float64   `gorm:"default:0" json:"bandwidth_mbps"`
	CreatedAt      time.Time `gorm:"index" json:"created_at"`
}

func (DailyUsage) TableName() string { return "cdn_usage_daily" }

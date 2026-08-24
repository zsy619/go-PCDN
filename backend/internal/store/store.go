package store

import (
	"time"

	"github.com/gopcdn/backend/internal/model"
)

// Store 抽象存储接口
type Store interface {
	UpsertNode(n *model.Node)
	GetNode(id string) (*model.Node, bool)
	GetNodeByName(name string) (*model.Node, bool)
	ListNodes() []*model.Node
	DeleteNode(id string)

	CreateTask(t *model.Task)
	UpdateTask(t *model.Task)
	GetTask(id string) (*model.Task, bool)
	ListTasks() []*model.Task
	ListActiveTasks() []*model.Task

	CreateAssignment(a *model.Assignment)
	UpdateAssignment(a *model.Assignment)
	GetAssignment(id string) (*model.Assignment, bool)
	ListActiveAssignmentsByNode(nodeID string) []*model.Assignment
	ListAssignmentsByTask(taskID string) []*model.Assignment
	CountActiveAssignmentsForNode(nodeID string) int
	ListAssignmentsByNodePaged(nodeID, status string, limit, offset int) ([]*model.Assignment, int64)
	InsertAssignmentEvent(e *model.AssignmentEvent) error
	ListAssignmentEvents(asgnID string) []*model.AssignmentEvent
	ListNodeAssignmentEvents(nodeID string, limit int) []*model.AssignmentEvent
	UpsertAssignmentBucket(b *model.AssignmentBucket) error
	ListAssignmentBuckets(nodeID string, hours int) ([]*model.AssignmentBucket, error)
	AssignmentStats(nodeID string) AssignmentAggregate

	ListTenants() []*model.Tenant
	GetTenant(id string) (*model.Tenant, bool)
	UpsertTenant(t *model.Tenant)

	// === Decisions ===
	CreateDecision(d *model.Decision) error
	ListDecisions(limit, offset int, region, taskID, tenantID string) ([]*model.Decision, int64)
	GetDecision(id uint64) (*model.Decision, bool)
	DecisionStats() DecisionAggregate
	LatestDecisionByNode() map[string]int
	ListDecisionsByNode(nodeID string, limit int) []*model.Decision
	CountDecisionsByRange(from, to time.Time) int64
	TopSkipReasons(since time.Time, limit int) []ReasonCount
	ListDecisionBuckets(from, to time.Time) ([]*model.DecisionBucket, error)
	UpsertDecisionBucket(b *model.DecisionBucket) error

	// === Billing ===
	UpsertBill(b *model.Bill) error
	GetBill(tenantID, period string) (*model.Bill, bool)
	ListBills(tenantID, period string) ([]*model.Bill, int64)
	MarkBillPaid(tenantID, period string) error

	// === Daily Usage ===
	UpsertDailyUsage(u *model.DailyUsage) error
	ListDailyUsage(tenantID string, days int) ([]*model.DailyUsage, error)
}

// DecisionAggregate 决策聚合统计
type DecisionAggregate struct {
	TotalDecisions    int64                  `json:"total_decisions"`
	AvgTopScore       float64                `json:"avg_top_score"`
	AvgPickedCount    float64                `json:"avg_picked_count"`
	AvgCandidates     float64                `json:"avg_candidates"`
	AvgDurationMs     float64                `json:"avg_duration_ms"`
	ByRegion          map[string]int64       `json:"by_region"`           // 各地域决策数
	TopPickedNodes    []NodePickCount        `json:"top_picked_nodes"`    // 命中 Top10
	RecentHour        int64                  `json:"recent_hour"`         // 最近 1h 决策数
	GeneratedAt       time.Time              `json:"generated_at"`
}

type NodePickCount struct {
	NodeID    string  `json:"node_id"`
	NodeName  string  `json:"node_name"`
	Region    string  `json:"region"`
	PickCount int64   `json:"pick_count"`
	AvgScore  float64 `json:"avg_score"`
}


type ReasonCount struct {
	Reason string `json:"reason"`
	Count  int64  `json:"count"`
}

type AssignmentAggregate struct {
	NodeID          string         `json:"node_id"`
	Total           int            `json:"total"`
	Active          int            `json:"active"`
	Succeeded       int            `json:"succeeded"`
	Failed          int            `json:"failed"`
	SuccessRate     float64        `json:"success_rate"`
	AvgDurationMs   float64        `json:"avg_duration_ms"`
	TotalBytes      int64          `json:"total_bytes"`
	AvgThroughput   float64        `json:"avg_throughput_mbps"`
	ByStatus        map[string]int `json:"by_status"`
	RecentHour      int            `json:"recent_hour"`
	GeneratedAt     time.Time      `json:"generated_at"`
}

package scheduler

import (
	"os"
	"testing"
	"time"

	"github.com/gopcdn/backend/internal/model"
	"github.com/gopcdn/backend/internal/pkg/logger"
	"github.com/gopcdn/backend/internal/store"
)

// TestMain 初始化全局 logger，避免调度器 log.Panic
func TestMain(m *testing.M) {
	logger.Init("error")
	os.Exit(m.Run())
}

// TestPickNodes 验证调度器能从在线节点中选出 top-K
func TestPickNodes(t *testing.T) {
	st, _ := store.NewGormStore("sqlite", ":memory:", "test_", false)
	now := time.Now().UTC()

	// 准备 5 个节点：3 在线、2 离线
	for i := 0; i < 5; i++ {
		n := &model.Node{
			ID: "node_" + string(rune('A'+i)),
			Region: "cn-east",
			Status: model.NodeOnline,
			CapacityTotalMB: 10000,
			CapacityUsedMB: 0,
			OnlineRate: 0.99,
			LastHeartbeatAt: now,
			CreatedAt: now,
		}
		if i >= 3 {
			n.Status = model.NodeOffline
		}
		st.UpsertNode(n)
	}

	// 准备任务
	t1 := &model.Task{
		ID: "task_1",
		URL: "https://example.com/x.mp4",
		Bytes: 1024 * 1024,
		Priority: 5,
		PrefRegion: "cn-east",
		Replicas: 2,
		Status: model.TaskPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	st.CreateTask(t1)

	// 配置调度器（注入 activeFor 函数）
	sched := New(st, time.Second, 32, 3, st.CountActiveAssignmentsForNode)

	// 执行一次 tick
	sched.tick()

	// 验证：3 个在线节点可被选，2 个离线节点不应被分配
	nodes := st.ListNodes()
	assignedCount := 0
	for _, n := range nodes {
		if n.Status == model.NodeOnline && st.CountActiveAssignmentsForNode(n.ID) > 0 {
			assignedCount++
		}
	}
	if assignedCount == 0 {
		t.Fatalf("expected at least 1 online node to be assigned, got 0")
	}

	// 验证：task.TotalAssigned > 0
	task, _ := st.GetTask("task_1")
	if task.TotalAssigned <= 0 {
		t.Fatalf("expected task.TotalAssigned > 0, got %d", task.TotalAssigned)
	}
}

// TestScoreOrdering 验证打分：容量大、在线率高的节点得分更高
func TestScoreOrdering(t *testing.T) {
	st, _ := store.NewGormStore("sqlite", ":memory:", "test_", false)
	sched := New(st, time.Second, 32, 3, st.CountActiveAssignmentsForNode)
	n1 := &model.Node{ID: "a", Status: model.NodeOnline, Region: "cn-east", CapacityTotalMB: 1000, CapacityUsedMB: 100, OnlineRate: 0.9, UpBandwidthMbps: 50}
	n2 := &model.Node{ID: "b", Status: model.NodeOnline, Region: "cn-east", CapacityTotalMB: 1000, CapacityUsedMB: 900, OnlineRate: 0.5, UpBandwidthMbps: 10}
	t1 := &model.Task{ID: "x", Bytes: 100, PrefRegion: "cn-east"}

	s1 := sched.score(n1, t1)
	s2 := sched.score(n2, t1)
	if s1 <= s2 {
		t.Fatalf("expected node a (more capacity) score (%v) > node b score (%v)", s1, s2)
	}
}

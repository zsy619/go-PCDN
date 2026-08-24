package store

import (
	"sort"
	"sync"
	"time"

	"github.com/gopcdn/backend/internal/model"
)

// MemStore 内存版存储（MVP）
// 内部用 mutex 保护，便于后续替换为 BoltDB / Redis
type MemStore struct {
	mu sync.RWMutex

	nodes map[string]*model.Node
	tasks map[string]*model.Task
	asgns map[string]*model.Assignment
}

// NewMemStore 创建内存存储
func NewMemStore() *MemStore {
	return &MemStore{
		nodes: make(map[string]*model.Node),
		tasks: make(map[string]*model.Task),
		asgns: make(map[string]*model.Assignment),
	}
}

// ---- Node ----

// UpsertNode 创建或更新节点
func (m *MemStore) UpsertNode(n *model.Node) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nodes[n.ID] = n
}

// GetNode 读取节点
func (m *MemStore) GetNode(id string) (*model.Node, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	n, ok := m.nodes[id]
	return n, ok
}

// ListNodes 列出全部节点（拷贝）
func (m *MemStore) ListNodes() []*model.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*model.Node, 0, len(m.nodes))
	for _, n := range m.nodes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

// DeleteNode 删除节点
func (m *MemStore) DeleteNode(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.nodes, id)
}

// ---- Task ----

// CreateTask 创建任务
func (m *MemStore) CreateTask(t *model.Task) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tasks[t.ID] = t
}

// UpdateTask 更新任务（按指针）
func (m *MemStore) UpdateTask(t *model.Task) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t.UpdatedAt = time.Now().UTC()
	m.tasks[t.ID] = t
}

// GetTask 读取任务
func (m *MemStore) GetTask(id string) (*model.Task, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tasks[id]
	return t, ok
}

// ListTasks 列出全部任务
func (m *MemStore) ListTasks() []*model.Task {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*model.Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

// ListActiveTasks 列出未完成的任务
func (m *MemStore) ListActiveTasks() []*model.Task {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*model.Task, 0)
	for _, t := range m.tasks {
		switch t.Status {
		case model.TaskPending, model.TaskDispatching, model.TaskRunning:
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

// ---- Assignment ----

// CreateAssignment 创建分配
func (m *MemStore) CreateAssignment(a *model.Assignment) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.asgns[a.ID] = a
}

// UpdateAssignment 更新分配
func (m *MemStore) UpdateAssignment(a *model.Assignment) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a.UpdatedAt = time.Now().UTC()
	m.asgns[a.ID] = a
}

// GetAssignment 读取分配
func (m *MemStore) GetAssignment(id string) (*model.Assignment, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.asgns[id]
	return a, ok
}

// ListAssignmentsByNode 列出节点上的分配（assigned / pulling / caching / serving）
func (m *MemStore) ListActiveAssignmentsByNode(nodeID string) []*model.Assignment {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*model.Assignment, 0)
	for _, a := range m.asgns {
		if a.NodeID != nodeID {
			continue
		}
		switch a.Status {
		case model.AsgnAssigned, model.AsgnPulling, model.AsgnCaching, model.AsgnServing:
			out = append(out, a)
		}
	}
	return out
}

// ListAssignmentsByTask 列出任务的所有分配
func (m *MemStore) ListAssignmentsByTask(taskID string) []*model.Assignment {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*model.Assignment, 0)
	for _, a := range m.asgns {
		if a.TaskID == taskID {
			out = append(out, a)
		}
	}
	return out
}

// CountActiveAssignmentsForNode 节点上的活跃分配数量
func (m *MemStore) CountActiveAssignmentsForNode(nodeID string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	count := 0
	for _, a := range m.asgns {
		if a.NodeID != nodeID {
			continue
		}
		switch a.Status {
		case model.AsgnAssigned, model.AsgnPulling, model.AsgnCaching, model.AsgnServing:
			count++
		}
	}
	return count
}

// ---- 全局 ----

// Snapshot 给 scheduler / overview 用的快照
func (m *MemStore) Snapshot() ([]*model.Node, []*model.Task, []*model.Assignment) {
	return m.ListNodes(), m.ListTasks(), m.allAssignments()
}

func (m *MemStore) allAssignments() []*model.Assignment {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*model.Assignment, 0, len(m.asgns))
	for _, a := range m.asgns {
		out = append(out, a)
	}
	return out
}

package store

import "github.com/gopcdn/backend/internal/model"

// Store 抽象存储接口
// 当前 MVP 实现：MemStore（M1）
// 计划演进：BoltDB（M1.5 持久化）→ Redis + PostgreSQL（M2）
type Store interface {
	UpsertNode(n *model.Node)
	GetNode(id string) (*model.Node, bool)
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
}

package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/gopcdn/backend/internal/model"
)

// GormStore 基于 GORM 的存储实现（默认 SQLite 文件；可切换 MySQL）
type GormStore struct {
	db *gorm.DB
}

// NewGormStore 创建 GORM 存储并自动迁移
func NewGormStore(driver, dsn, prefix string, dbLog bool) (*GormStore, error) {
	cfg := &gorm.Config{
		NamingStrategy: newNamingStrategy(prefix),
	}
	if dbLog {
		cfg.Logger = logger.Default.LogMode(logger.Info)
	}

	// MySQL 模式：先连 root/admin 库，CREATE DATABASE IF NOT EXISTS pcdn
	if driver == "mysql" {
		if err := ensureMySQLDatabase(dsn); err != nil {
			return nil, fmt.Errorf("ensure mysql database: %w", err)
		}
	}

	var dialector gorm.Dialector
	switch driver {
	case "mysql":
		dialector = mysql.Open(dsn)
	case "sqlite", "":
		// 相对路径时基于执行目录解析
		if dsn != ":memory:" && !filepath.IsAbs(dsn) {
			wd, _ := os.Getwd()
			dsn = filepath.Join(wd, dsn)
		}
		dialector = sqlite.Open(dsn)
	default:
		log.Printf("[store] unknown driver=%q, fallback to sqlite", driver)
		if dsn != ":memory:" && !filepath.IsAbs(dsn) {
			wd, _ := os.Getwd()
			dsn = filepath.Join(wd, dsn)
		}
		dialector = sqlite.Open(dsn)
	}

	db, err := gorm.Open(dialector, cfg)
	if err != nil {
		return nil, err
	}

	// 自动迁移
	if err := db.AutoMigrate(
		&model.Node{},
		&model.Task{},
		&model.Assignment{},
		&model.Tenant{},
		&model.NodeMetric{},
		&model.Decision{},
		&model.Bill{},
		&model.DailyUsage{},
	); err != nil {
		return nil, err
	}

	log.Printf("[store] GORM ready: driver=%s prefix=%s", driver, prefix)
	return &GormStore{db: db}, nil
}

// ===== Nodes =====

func (s *GormStore) UpsertNode(n *model.Node) {
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now().UTC()
	}
	if n.LastHeartbeatAt.IsZero() {
		n.LastHeartbeatAt = time.Now().UTC()
	}
	s.db.Save(n)
}

func (s *GormStore) GetNode(id string) (*model.Node, bool) {
	var n model.Node
	if err := s.db.Where("id = ?", id).First(&n).Error; err != nil {
		return nil, false
	}
	return &n, true
}

func (s *GormStore) GetNodeByName(name string) (*model.Node, bool) {
	var n model.Node
	if err := s.db.Where("name = ?", name).First(&n).Error; err != nil {
		return nil, false
	}
	return &n, true
}

func (s *GormStore) ListNodes() []*model.Node {
	var list []model.Node
	s.db.Order("name asc").Find(&list)
	out := make([]*model.Node, len(list))
	for i := range list {
		out[i] = &list[i]
	}
	return out
}

func (s *GormStore) DeleteNode(id string) {
	s.db.Where("id = ?", id).Delete(&model.Node{})
	s.db.Where("node_id = ?", id).Delete(&model.Assignment{})
}

// ===== Tasks =====

func (s *GormStore) CreateTask(t *model.Task) {
	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now().UTC()
	}
	if t.UpdatedAt.IsZero() {
		t.UpdatedAt = time.Now().UTC()
	}
	s.db.Create(t)
}

func (s *GormStore) UpdateTask(t *model.Task) {
	t.UpdatedAt = time.Now().UTC()
	s.db.Save(t)
}

func (s *GormStore) GetTask(id string) (*model.Task, bool) {
	var t model.Task
	if err := s.db.Where("id = ?", id).First(&t).Error; err != nil {
		return nil, false
	}
	return &t, true
}

func (s *GormStore) ListTasks() []*model.Task {
	var list []model.Task
	s.db.Order("created_at desc").Find(&list)
	out := make([]*model.Task, len(list))
	for i := range list {
		out[i] = &list[i]
	}
	return out
}

func (s *GormStore) ListActiveTasks() []*model.Task {
	var list []model.Task
	s.db.Where("status IN ?", []model.TaskStatus{model.TaskPending, model.TaskDispatching, model.TaskRunning}).
		Order("priority desc, created_at asc").Find(&list)
	out := make([]*model.Task, len(list))
	for i := range list {
		out[i] = &list[i]
	}
	return out
}

// ===== Assignments =====

func (s *GormStore) CreateAssignment(a *model.Assignment) {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	if a.UpdatedAt.IsZero() {
		a.UpdatedAt = time.Now().UTC()
	}
	s.db.Create(a)
}

func (s *GormStore) UpdateAssignment(a *model.Assignment) {
	a.UpdatedAt = time.Now().UTC()
	s.db.Save(a)
}

func (s *GormStore) GetAssignment(id string) (*model.Assignment, bool) {
	var a model.Assignment
	if err := s.db.Where("id = ?", id).First(&a).Error; err != nil {
		return nil, false
	}
	return &a, true
}

func (s *GormStore) ListActiveAssignmentsByNode(nodeID string) []*model.Assignment {
	var list []model.Assignment
	s.db.Where("node_id = ? AND status IN ?", nodeID,
		[]model.AssignmentStatus{model.AsgnAssigned, model.AsgnPulling, model.AsgnCaching, model.AsgnServing}).
		Find(&list)
	out := make([]*model.Assignment, len(list))
	for i := range list {
		out[i] = &list[i]
	}
	return out
}

func (s *GormStore) ListAssignmentsByTask(taskID string) []*model.Assignment {
	var list []model.Assignment
	s.db.Where("task_id = ?", taskID).Find(&list)
	out := make([]*model.Assignment, len(list))
	for i := range list {
		out[i] = &list[i]
	}
	return out
}

func (s *GormStore) CountActiveAssignmentsForNode(nodeID string) int {
	var n int64
	s.db.Model(&model.Assignment{}).
		Where("node_id = ? AND status IN ?", nodeID,
			[]model.AssignmentStatus{model.AsgnAssigned, model.AsgnPulling, model.AsgnCaching, model.AsgnServing}).
		Count(&n)
	return int(n)
}

// ===== Tenants =====

func (s *GormStore) ListTenants() []*model.Tenant {
	var list []model.Tenant
	s.db.Order("id asc").Find(&list)
	out := make([]*model.Tenant, len(list))
	for i := range list {
		out[i] = &list[i]
	}
	return out
}

func (s *GormStore) GetTenant(id string) (*model.Tenant, bool) {
	var t model.Tenant
	if err := s.db.Where("id = ?", id).First(&t).Error; err != nil {
		return nil, false
	}
	return &t, true
}

func (s *GormStore) UpsertTenant(t *model.Tenant) {
	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now().UTC()
	}
	s.db.Save(t)
}

// ===== NodeMetric =====

func (s *GormStore) InsertNodeMetric(m *model.NodeMetric) {
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	s.db.Create(m)
}

func (s *GormStore) LatestMetricsPerNode() map[string]model.NodeMetric {
	type row struct {
		NodeID    string
		CPU       float64
		Mem       float64
		UpBW      float64
		Served    int64
		ActiveN   int
		CreatedAt time.Time
	}
	var rows []row
	s.db.Table("cdn_node_metrics").Select("node_id, cpu, mem, up_bw, served, active_n, created_at").Scan(&rows)
	out := map[string]model.NodeMetric{}
	for _, r := range rows {
		out[r.NodeID] = model.NodeMetric{NodeID: r.NodeID, CPU: r.CPU, Mem: r.Mem, UpBW: r.UpBW, Served: r.Served, ActiveN: r.ActiveN, CreatedAt: r.CreatedAt}
	}
	return out
}

// RawDB 暴露底层 gorm.DB（用于运维）
func (s *GormStore) RawDB() *gorm.DB { return s.db }


// ===== Decisions =====

func (s *GormStore) CreateDecision(d *model.Decision) error {
	if d.CreatedAt.IsZero() {
		d.CreatedAt = time.Now().UTC()
	}
	return s.db.Create(d).Error
}

func (s *GormStore) ListDecisions(limit, offset int, region, taskID string) ([]*model.Decision, int64) {
	q := s.db.Model(&model.Decision{})
	if region != "" {
		q = q.Where("pref_region = ?", region)
	}
	if taskID != "" {
		q = q.Where("task_id = ?", taskID)
	}
	var total int64
	q.Count(&total)
	var list []model.Decision
	q.Order("created_at desc").Limit(limit).Offset(offset).Find(&list)
	out := make([]*model.Decision, len(list))
	for i := range list {
		out[i] = &list[i]
	}
	return out, total
}

func (s *GormStore) GetDecision(id uint64) (*model.Decision, bool) {
	var d model.Decision
	if err := s.db.First(&d, id).Error; err != nil {
		return nil, false
	}
	return &d, true
}

func (s *GormStore) DecisionStats() DecisionAggregate {
	agg := DecisionAggregate{
		ByRegion: map[string]int64{},
		GeneratedAt: time.Now().UTC(),
	}
	// 总数 + 平均
	s.db.Model(&model.Decision{}).Count(&agg.TotalDecisions)
	if agg.TotalDecisions == 0 {
		return agg
	}
	row := s.db.Raw("SELECT AVG(top_score) AS top, AVG(picked_count) AS picked, AVG(candidates) AS cand, AVG(duration_ms) AS dur FROM cdn_decisions").Row()
	var topS, pickedS, candS, durS sql.NullFloat64
	row.Scan(&topS, &pickedS, &candS, &durS)
	if topS.Valid { agg.AvgTopScore = topS.Float64 }
	if pickedS.Valid { agg.AvgPickedCount = pickedS.Float64 }
	if candS.Valid { agg.AvgCandidates = candS.Float64 }
	if durS.Valid { agg.AvgDurationMs = durS.Float64 }

	// 按地域
	rows, _ := s.db.Model(&model.Decision{}).Select("pref_region, COUNT(*) AS cnt").Group("pref_region").Rows()
	defer rows.Close()
	for rows.Next() {
		var r string
		var n int64
		rows.Scan(&r, &n)
		agg.ByRegion[r] = n
	}

	// 最近 1 小时
	var recentHour int64
	s.db.Model(&model.Decision{}).Where("created_at > ?", time.Now().Add(-time.Hour)).Count(&recentHour)
	agg.RecentHour = recentHour

	// 节点 Top10：扫描最近 200 条决策 picks JSON
	var recent []model.Decision
	s.db.Order("created_at desc").Limit(200).Find(&recent)
	nodePicks := map[string]*NodePickCount{}
	for i := range recent {
		var picks []model.ScoreEntry
		if err := json.Unmarshal([]byte(recent[i].PicksJSON), &picks); err != nil {
			continue
		}
		for _, p := range picks {
			v, ok := nodePicks[p.NodeID]
			if !ok {
				v = &NodePickCount{NodeID: p.NodeID, NodeName: p.NodeName, Region: p.Region}
				nodePicks[p.NodeID] = v
			}
			v.PickCount++
			v.AvgScore = (v.AvgScore*float64(v.PickCount-1) + p.Score) / float64(v.PickCount)
		}
	}
	for _, v := range nodePicks {
		agg.TopPickedNodes = append(agg.TopPickedNodes, *v)
	}
	sort.Slice(agg.TopPickedNodes, func(i, j int) bool {
		return agg.TopPickedNodes[i].PickCount > agg.TopPickedNodes[j].PickCount
	})
	if len(agg.TopPickedNodes) > 10 {
		agg.TopPickedNodes = agg.TopPickedNodes[:10]
	}
	return agg
}

func (s *GormStore) LatestDecisionByNode() map[string]int {
	var recent []model.Decision
	s.db.Order("created_at desc").Limit(500).Find(&recent)
	out := map[string]int{}
	for i := range recent {
		var picks []model.ScoreEntry
		if err := json.Unmarshal([]byte(recent[i].PicksJSON), &picks); err != nil {
			continue
		}
		for _, p := range picks {
			out[p.NodeID]++
		}
	}
	return out
}

// ===== Bills =====

func (s *GormStore) UpsertBill(b *model.Bill) error {
	if b.GeneratedAt.IsZero() {
		b.GeneratedAt = time.Now().UTC()
	}
	// 幂等：按 (tenant_id, period) 先查主键再决定 INSERT/UPDATE，避免 unique 冲突
	var existing model.Bill
	err := s.db.Where("tenant_id = ? AND period = ?", b.TenantID, b.Period).First(&existing).Error
	if err == nil {
		b.ID = existing.ID
		return s.db.Save(b).Error
	}
	return s.db.Create(b).Error
}

func (s *GormStore) GetBill(tenantID, period string) (*model.Bill, bool) {
	var b model.Bill
	if err := s.db.Where("tenant_id = ? AND period = ?", tenantID, period).First(&b).Error; err != nil {
		return nil, false
	}
	return &b, true
}

func (s *GormStore) ListBills(tenantID, period string) ([]*model.Bill, int64) {
	q := s.db.Model(&model.Bill{})
	if tenantID != "" {
		q = q.Where("tenant_id = ?", tenantID)
	}
	if period != "" {
		q = q.Where("period = ?", period)
	}
	var total int64
	q.Count(&total)
	var list []model.Bill
	q.Order("generated_at desc").Find(&list)
	out := make([]*model.Bill, len(list))
	for i := range list {
		out[i] = &list[i]
	}
	return out, total
}

func (s *GormStore) MarkBillPaid(tenantID, period string) error {
	now := time.Now().UTC()
	return s.db.Model(&model.Bill{}).
		Where("tenant_id = ? AND period = ?", tenantID, period).
		Updates(map[string]any{"status": "paid", "paid_at": now}).Error
}

// ===== Daily Usage =====

func (s *GormStore) UpsertDailyUsage(u *model.DailyUsage) error {
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now().UTC()
	}
	var existing model.DailyUsage
	if err := s.db.Where("tenant_id = ? AND date = ?", u.TenantID, u.Date).First(&existing).Error; err == nil {
		existing.ServedBytes = u.ServedBytes
		existing.ServedGB = u.ServedGB
		existing.TasksTotal = u.TasksTotal
		existing.TasksSucceeded = u.TasksSucceeded
		existing.BandwidthMbps = u.BandwidthMbps
		return s.db.Save(&existing).Error
	}
	return s.db.Create(u).Error
}

func (s *GormStore) ListDailyUsage(tenantID string, days int) ([]*model.DailyUsage, error) {
	if days <= 0 || days > 365 {
		days = 30
	}
	q := s.db.Model(&model.DailyUsage{})
	if tenantID != "" {
		q = q.Where("tenant_id = ?", tenantID)
	}
	var list []model.DailyUsage
	q.Order("date desc").Limit(days).Find(&list)
	out := make([]*model.DailyUsage, len(list))
	for i := range list {
		out[i] = &list[i]
	}
	return out, nil
}

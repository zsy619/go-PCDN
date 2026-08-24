package scheduler

import (
	"context"
	"strings"
	"encoding/json"
	"sort"
	"sync"
	"time"

	"github.com/gopcdn/backend/internal/model"
	"github.com/gopcdn/backend/internal/pkg/idgen"
	"github.com/gopcdn/backend/internal/pkg/logger"
	"github.com/gopcdn/backend/internal/store"
	"go.uber.org/zap"
)

// Scheduler 任务调度器（MVP：基于节点状态与资源余量的简单打分）
type Scheduler struct {
	st store.Store
	tickInterval time.Duration
	batchSize int
	pickTopK int
	activeFor func(nodeID string) int

	mu sync.Mutex
	stopCh chan struct{}
	// recentDecisions 最近 N 条调度决策（前端可视化）
	recentDecisions []DecisionLog
}

// DecisionLog 单条调度决策日志
type DecisionLog struct {
	At      time.Time        `json:"at"`
	TaskID  string           `json:"task_id"`
	URL     string           `json:"url"`
	PrefRegion string        `json:"pref_region"`
	Picks   []ScoreBreakdown `json:"picks"`     // 选中的节点（含评分）
	Skipped []ScoreBreakdown `json:"skipped"`   // 未选中的节点（含评分）
}

// recordDecision 记录一次调度决策（保留内存最近 50 条 + 异步写入 DB）
func (s *Scheduler) recordDecision(log DecisionLog) {
	start := time.Now()
	s.mu.Lock()
	s.recentDecisions = append(s.recentDecisions, log)
	if len(s.recentDecisions) > 50 {
		s.recentDecisions = s.recentDecisions[len(s.recentDecisions)-50:]
	}
	s.mu.Unlock()
	// 异步写入 DB
	go func() {
		picksJSON, _ := json.Marshal(scoreEntriesFromLog(log.Picks, true))
		skippedJSON, _ := json.Marshal(scoreEntriesFromLog(log.Skipped, false))
		avg := 0.0
		for _, s := range log.Skipped {
			avg += s.Total
		}
		if len(log.Picks)+len(log.Skipped) > 0 {
			avg = avg / float64(len(log.Skipped)+len(log.Picks))
		}
		top := 0.0
		if len(log.Picks) > 0 {
			top = log.Picks[0].Total
		}
		// 选中节点 ID 列表（逗号分隔，便于 LIKE 查询）
		nodeIDs := make([]string, 0, len(log.Picks))
		for _, p := range log.Picks {
			nodeIDs = append(nodeIDs, p.NodeID)
		}
		// 跳过原因统计
		reasonCnt := map[string]int{}
		for _, sk := range scoreEntriesFromLog(log.Skipped, false) {
			reasonCnt[sk.Reason]++
		}
		reasonJSON, _ := json.Marshal(reasonCnt)
		// 分数离散度 = top - 最低分
		spread := 0.0
		minS := top
		for _, sk := range log.Skipped {
			if sk.Total < minS { minS = sk.Total }
		}
		if minS < top { spread = top - minS }
		// 结果分类
		result := "ok"
		if len(log.Picks) == 0 && len(log.Skipped) == 0 {
			result = "no_candidates"
		} else if len(log.Picks) == 0 {
			result = "failed"
		}
		// 关联租户：根据 task_id 查
		var tenantID string
		if t, ok := s.st.GetTask(log.TaskID); ok && t != nil && t.TenantID != "" {
			tenantID = t.TenantID
		}
		d := &model.Decision{
			TaskID:       log.TaskID,
			TenantID:     tenantID,
			URL:          log.URL,
			PrefRegion:   log.PrefRegion,
			ReplicasNeed: len(log.Picks),
			Candidates:   len(log.Picks) + len(log.Skipped),
			PickedCount:  len(log.Picks),
			TopScore:     top,
			AvgScore:     avg,
			ScoreSpread:  spread,
			PicksJSON:    string(picksJSON),
			SkippedJSON:  string(skippedJSON),
			PickNodeIDs:  strings.Join(nodeIDs, ","),
			SkipReasons:  string(reasonJSON),
			Result:       result,
			DurationMs:   time.Since(start).Milliseconds(),
			CreatedAt:    log.At,
		}
		_ = s.st.CreateDecision(d)
	}()
}

// scoreEntriesFromLog 把内存 ScoreBreakdown 转为 DB ScoreEntry
func scoreEntriesFromLog(sbs []ScoreBreakdown, picked bool) []model.ScoreEntry {
	out := make([]model.ScoreEntry, 0, len(sbs))
	for _, sb := range sbs {
		reason := "高分命中"
		if !picked {
			switch {
			case !sb.SameRegionHit:
				reason = "异地节点（同地域已饱和）"
			case sb.FreeRatio < 0.2:
				reason = "剩余容量不足"
			case sb.OnlineRate < 0.7:
				reason = "在线率偏低"
			case sb.ActiveTasks > 5:
				reason = "节点负载过高"
			case sb.BandwidthMbps < 10:
				reason = "上行带宽不足"
			default:
				reason = "分数排名靠后"
			}
		}
		out = append(out, model.ScoreEntry{
			NodeID:      sb.NodeID,
			NodeName:    sb.NodeName,
			Region:      sb.Region,
			Score:       sb.Total,
			Picked:      picked,
			Reason:      reason,
			OnlineRate:  sb.OnlineRate,
			FreeRatio:   sb.FreeRatio,
			UpBandwidth: sb.BandwidthMbps,
			SameRegion:  sb.SameRegionHit,
		})
	}
	return out
}

// RecentDecisions 返回最近的调度决策副本
func (s *Scheduler) RecentDecisions() []DecisionLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]DecisionLog, len(s.recentDecisions))
	copy(out, s.recentDecisions)
	return out
}

// New 创建调度器
// activeFor 用于查询节点的活跃分配数
func New(st store.Store, tickInterval time.Duration, batchSize, pickTopK int, activeFor func(nodeID string) int) *Scheduler {
	if activeFor == nil {
		activeFor = func(string) int { return 0 }
	}
	return &Scheduler{
		st: st,
		tickInterval: tickInterval,
		batchSize: batchSize,
		pickTopK: pickTopK,
		activeFor: activeFor,
		stopCh: make(chan struct{}),
	}
}

// Start 启动调度循环
func (s *Scheduler) Start(ctx context.Context) {
	t := time.NewTicker(s.tickInterval)
	defer t.Stop()
	logger.L.Info("scheduler started", zap.Duration("tick", s.tickInterval))
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-t.C:
			s.tick()
		}
	}
}

// Stop 停止调度循环
func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	select {
	case <-s.stopCh:
	default:
		close(s.stopCh)
	}
}

// tick 一次调度迭代：处理 pending 任务 + 推进 task 状态
func (s *Scheduler) tick() {
	nodes := s.st.ListNodes()
	tasks := s.st.ListActiveTasks()

	if len(nodes) == 0 {
		logger.L.Debug("scheduler: no nodes available")
	}

	budget := s.batchSize
	for _, t := range tasks {
		if budget <= 0 {
			break
		}
		// pending / dispatching / running 全部进入分配逻辑
		if t.Status != model.TaskPending && t.Status != model.TaskDispatching && t.Status != model.TaskRunning {
			continue
		}
		if t.Status == model.TaskPending {
			t.Status = model.TaskDispatching
			s.st.UpdateTask(t)
		}
		need := t.Replicas - t.TotalAssigned
		if need <= 0 {
			s.advanceTaskStatus(t)
			continue
		}
		picks := s.pickNodes(nodes, t, need)
		for _, n := range picks {
			now := time.Now().UTC()
			// 查租户名
			var tenantName string
			if t.TenantID != "" {
				if tn, ok := s.st.GetTenant(t.TenantID); ok && tn != nil {
					tenantName = tn.Name
				}
			}
			asgn := &model.Assignment{
				ID:         idgen.NewWithPrefix("asgn"),
				TaskID:     t.ID,
				NodeID:     n.ID,
				TenantID:   t.TenantID,
				TenantName: tenantName,
				PrefRegion: t.PrefRegion,
				URL:        t.URL,
				Status:     model.AsgnAssigned,
				Progress:   0,
				TotalBytes: t.Bytes,
				ScheduledAt: now,
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			s.st.CreateAssignment(asgn)
			t.TotalAssigned++
			budget--
			logger.L.Info("dispatch",
				zap.String("task", t.ID),
				zap.String("node", n.ID),
			)
		}
		s.st.UpdateTask(t)
		s.advanceTaskStatus(t)
	}
}

// pickNodes 选节点（M2：返回评分详情）
func (s *Scheduler) pickNodes(nodes []*model.Node, t *model.Task, need int) []*model.Node {
	picks, _ := s.pickNodesWithScores(nodes, t, need)
	return picks
}

// pickNodesWithScores 返回选中的节点 + 所有候选节点的评分（含未选中）
func (s *Scheduler) pickNodesWithScores(nodes []*model.Node, t *model.Task, need int) ([]*model.Node, []ScoreBreakdown) {
	type cand struct {
		node *model.Node
		score ScoreBreakdown
	}
	var candidates []cand
	for _, n := range nodes {
		if n.Status != model.NodeOnline {
			continue
		}
		if n.FreeCapacityMB() < int(t.Bytes/1024/1024) {
			continue
		}
		// 已被本任务分过的不再分
		already := false
		for _, a := range s.st.ListAssignmentsByTask(t.ID) {
			if a.NodeID == n.ID && a.Status != model.AsgnFailed {
				already = true
				break
			}
		}
		if already {
			continue
		}
		candidates = append(candidates, cand{node: n, score: s.scoreBreakdown(n, t)})
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].score.Total > candidates[j].score.Total
	})
	n := need
	if n > len(candidates) {
		n = len(candidates)
	}
	if n > s.pickTopK {
		n = s.pickTopK
	}
	picks := make([]*model.Node, n)
	allScores := make([]ScoreBreakdown, 0, len(candidates))
	pickScores := make([]ScoreBreakdown, 0, n)
	for i := 0; i < n; i++ {
		picks[i] = candidates[i].node
		pickScores = append(pickScores, candidates[i].score)
	}
	for _, c := range candidates {
		allScores = append(allScores, c.score)
	}
	// 把 picks 信息存入决策缓存
	s.recordDecision(DecisionLog{
		At:         time.Now().UTC(),
		TaskID:     t.ID,
		URL:        t.URL,
		PrefRegion: t.PrefRegion,
		Picks:      pickScores,
		Skipped:    allScores[n:],
	})
	return picks, allScores
}

// ScoreBreakdown 调度评分分项（M2 增强版）
type ScoreBreakdown struct {
	NodeID         string  `json:"node_id"`
	NodeName       string  `json:"node_name"`
	Region         string  `json:"region"`
	SameRegionHit  bool    `json:"same_region_hit"`
	SameRegion     float64 `json:"same_region"`     // 2 * [0|1]
	FreeRatio      float64 `json:"free_ratio"`      // 0~1
	FreeRatioScore float64 `json:"free_ratio_score"` // 3 * freeRatio
	OnlineRate     float64 `json:"online_rate"`
	OnlineRateScore float64 `json:"online_rate_score"` // 1 * onlineRate
	ActiveTasks    int     `json:"active_tasks"`
	LoadScore      float64 `json:"load_score"`      // -2 * load
	BandwidthMbps  float64 `json:"bandwidth_mbps"`
	BandwidthScore float64 `json:"bandwidth_score"` // 0.5 * (bw/100)
	Total          float64 `json:"total"`
}

// score 节点评分（M2 详细版）
func (s *Scheduler) score(n *model.Node, t *model.Task) float64 {
	return s.scoreBreakdown(n, t).Total
}

// scoreBreakdown 计算评分并返回分项
func (s *Scheduler) scoreBreakdown(n *model.Node, t *model.Task) ScoreBreakdown {
	sameRegion := 0.0
	sameRegionHit := false
	if t.PrefRegion != "" && n.Region == t.PrefRegion {
		sameRegion = 1.0
		sameRegionHit = true
	}
	freeRatio := 0.0
	if n.CapacityTotalMB > 0 {
		freeRatio = float64(n.FreeCapacityMB()) / float64(n.CapacityTotalMB)
	}
	active := s.activeFor(n.ID)
	load := float64(active) / 10.0
	if load > 1.0 {
		load = 1.0
	}
	bw := n.UpBandwidthMbps
	bd := ScoreBreakdown{
		NodeID:          n.ID,
		NodeName:        n.Name,
		Region:          n.Region,
		SameRegionHit:   sameRegionHit,
		SameRegion:      2.0 * sameRegion,
		FreeRatio:       freeRatio,
		FreeRatioScore:  3.0 * freeRatio,
		OnlineRate:      n.OnlineRate,
		OnlineRateScore: 1.0 * n.OnlineRate,
		ActiveTasks:     active,
		LoadScore:       -2.0 * load,
		BandwidthMbps:   bw,
		BandwidthScore:  0.5 * (bw / 100.0),
	}
	bd.Total = bd.SameRegion + bd.FreeRatioScore + bd.OnlineRateScore + bd.LoadScore + bd.BandwidthScore
	return bd
}

// advanceTaskStatus 根据所有 assignment 状态推进 task 状态
func (s *Scheduler) advanceTaskStatus(t *model.Task) {
	all := s.st.ListAssignmentsByTask(t.ID)
	if len(all) == 0 {
		return
	}
	done, failed := 0, 0
	for _, a := range all {
		switch a.Status {
		case model.AsgnDone:
			done++
		case model.AsgnFailed:
			failed++
		}
	}
	t.TotalSucceeded = done
	t.TotalFailed = failed

	if t.TotalAssigned >= t.Replicas {
		t.Status = model.TaskRunning
	}
	if done >= t.Replicas {
		t.Status = model.TaskSucceeded
		now := time.Now().UTC()
		t.FinishedAt = &now
	}
	s.st.UpdateTask(t)
}

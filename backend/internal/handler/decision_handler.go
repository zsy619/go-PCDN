package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/gopcdn/backend/internal/model"
	"github.com/gopcdn/backend/internal/pkg/response"
	"github.com/gopcdn/backend/internal/store"
)

// DecisionHandler 决策历史 API
type DecisionHandler struct {
	st store.Store
}

func NewDecisionHandler(st store.Store) *DecisionHandler {
	return &DecisionHandler{st: st}
}

// List 决策列表（分页 + 多维过滤）
// GET /api/v1/decisions?limit=&offset=&region=&task_id=&tenant_id=
func (h *DecisionHandler) List(_ context.Context, c *app.RequestContext) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	offset, _ := strconv.Atoi(c.Query("offset"))
	if offset < 0 {
		offset = 0
	}
	region := c.Query("region")
	taskID := c.Query("task_id")
	tenantID := c.Query("tenant_id")
	list, total := h.st.ListDecisions(limit, offset, region, taskID, tenantID)
	out := make([]map[string]any, 0, len(list))
	for _, d := range list {
		out = append(out, decisionToMap(d))
	}
	response.OK(c, map[string]any{
		"list":   out,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// Detail 单条决策详情
// GET /api/v1/decisions/:id
func (h *DecisionHandler) Detail(_ context.Context, c *app.RequestContext) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(consts.StatusBadRequest, map[string]any{"code": response.CodeBadRequest, "msg": "invalid id"})
		return
	}
	d, ok := h.st.GetDecision(id)
	if !ok {
		c.JSON(consts.StatusNotFound, map[string]any{"code": response.CodeNotFound, "msg": "decision not found"})
		return
	}
	response.OK(c, decisionToMap(d))
}

// Stats 决策聚合统计
// GET /api/v1/decisions/stats
func (h *DecisionHandler) Stats(_ context.Context, c *app.RequestContext) {
	agg := h.st.DecisionStats()
	response.OK(c, agg)
}

// ByNode 节点命中率（最近 500 次决策）
// GET /api/v1/decisions/by-node
func (h *DecisionHandler) ByNode(_ context.Context, c *app.RequestContext) {
	res := h.st.LatestDecisionByNode()
	response.OK(c, res)
}

// ByNodeID 单节点历史决策
// GET /api/v1/decisions/node/:node_id?limit=20
func (h *DecisionHandler) ByNodeID(_ context.Context, c *app.RequestContext) {
	nodeID := c.Param("node_id")
	limit, _ := strconv.Atoi(c.Query("limit"))
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	list := h.st.ListDecisionsByNode(nodeID, limit)
	out := make([]map[string]any, 0, len(list))
	for _, d := range list {
		out = append(out, decisionToMap(d))
	}
	response.OK(c, map[string]any{"node_id": nodeID, "list": out, "count": len(out)})
}

// Timeline 时间线分桶（小时粒度）
// GET /api/v1/decisions/timeline?hours=24
func (h *DecisionHandler) Timeline(_ context.Context, c *app.RequestContext) {
	hours, _ := strconv.Atoi(c.Query("hours"))
	if hours <= 0 || hours > 168 {
		hours = 24
	}
	to := time.Now().UTC()
	from := to.Add(-time.Duration(hours) * time.Hour)
	buckets, err := h.st.ListDecisionBuckets(from, to)
	if err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	out := make([]map[string]any, 0, len(buckets))
	for _, b := range buckets {
		var byRegion map[string]int
		_ = json.Unmarshal([]byte(b.ByRegionJSON), &byRegion)
		if byRegion == nil {
			byRegion = map[string]int{}
		}
		out = append(out, map[string]any{
			"bucket":          b.Bucket,
			"total":           b.Total,
			"succeeded":       b.Succeeded,
			"avg_top_score":   b.AvgTopScore,
			"avg_candidates":  b.AvgCandidates,
			"avg_picked":      b.AvgPicked,
			"by_region":       byRegion,
			"success_rate":    safeRate(b.Succeeded, b.Total),
			"updated_at":      b.UpdatedAt,
		})
	}
	response.OK(c, map[string]any{
		"from":   from,
		"to":     to,
		"hours":  hours,
		"points": out,
	})
}

// SkipReasons 跳过原因 Top N
// GET /api/v1/decisions/reasons?hours=24&limit=10
func (h *DecisionHandler) SkipReasons(_ context.Context, c *app.RequestContext) {
	hours, _ := strconv.Atoi(c.Query("hours"))
	if hours <= 0 || hours > 720 {
		hours = 24
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	since := time.Now().UTC().Add(-time.Duration(hours) * time.Hour)
	reasons := h.st.TopSkipReasons(since, limit)
	response.OK(c, map[string]any{"since": since, "hours": hours, "reasons": reasons})
}

// Seed 注入历史测试数据
// POST /api/v1/admin/seed-decisions?count=200&hours=48
func (h *DecisionHandler) Seed(_ context.Context, c *app.RequestContext) {
	count, _ := strconv.Atoi(c.Query("count"))
	if count <= 0 || count > 5000 {
		count = 200
	}
	hours, _ := strconv.Atoi(c.Query("hours"))
	if hours <= 0 || hours > 168 {
		hours = 48
	}
	n := seedDecisionHistory(h.st, count, hours)
	response.OK(c, map[string]any{"created": n, "hours": hours})
}

func safeRate(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b) * 100
}

func decisionToMap(d *model.Decision) map[string]any {
	var picks []model.ScoreEntry
	var skipped []model.ScoreEntry
	_ = json.Unmarshal([]byte(d.PicksJSON), &picks)
	_ = json.Unmarshal([]byte(d.SkippedJSON), &skipped)
	if picks == nil {
		picks = []model.ScoreEntry{}
	}
	if skipped == nil {
		skipped = []model.ScoreEntry{}
	}
	var skipReasons map[string]int
	_ = json.Unmarshal([]byte(d.SkipReasons), &skipReasons)
	if skipReasons == nil {
		skipReasons = map[string]int{}
	}
	var pickIDs []string
	if d.PickNodeIDs != "" {
		for _, id := range splitCSV(d.PickNodeIDs) {
			if id != "" {
				pickIDs = append(pickIDs, id)
			}
		}
	}
	return map[string]any{
		"id":            d.ID,
		"task_id":       d.TaskID,
		"tenant_id":     d.TenantID,
		"url":           d.URL,
		"pref_region":   d.PrefRegion,
		"replicas_need": d.ReplicasNeed,
		"candidates":    d.Candidates,
		"picked_count":  d.PickedCount,
		"top_score":     d.TopScore,
		"avg_score":     d.AvgScore,
		"score_spread":  d.ScoreSpread,
		"duration_ms":   d.DurationMs,
		"result":        d.Result,
		"created_at":    d.CreatedAt,
		"picks":         picks,
		"skipped":       skipped,
		"pick_node_ids": pickIDs,
		"skip_reasons":  skipReasons,
	}
}

func splitCSV(s string) []string {
	out := []string{}
	cur := ""
	for _, ch := range s {
		if ch == ',' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
		} else {
			cur += string(ch)
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// seedDecisionHistory 生成 N 条历史决策，均匀分布在 hours 小时内
func seedDecisionHistory(st store.Store, n, hours int) int {
	nodes := st.ListNodes()
	if len(nodes) == 0 {
		return 0
	}
	regions := []string{"cn-east", "cn-south", "cn-north", "global"}
	reasons := []string{"异地节点（同地域已饱和）", "剩余容量不足", "在线率偏低", "节点负载过高", "上行带宽不足", "分数排名靠后"}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	now := time.Now().UTC()
	created := 0
	for i := 0; i < n; i++ {
		ts := now.Add(-time.Duration(r.Intn(hours*60)) * time.Minute)
		pref := regions[r.Intn(len(regions))]
		taskID := fmt.Sprintf("task_seed_%d_%d", ts.Unix(), i)
		// 模拟 3~10 候选
		candN := 3 + r.Intn(8)
		candidates := make([]model.ScoreEntry, 0, candN)
		for j := 0; j < candN; j++ {
			node := nodes[r.Intn(len(nodes))]
			free := 0.3 + r.Float64()*0.7
			online := 0.6 + r.Float64()*0.4
			bw := 20.0 + r.Float64()*200
			score := 2*boolToFloat(node.Region == pref) + 3*free + 1*online - 2*r.Float64() + 0.5*(bw/100)
			candidates = append(candidates, model.ScoreEntry{
				NodeID:      node.ID,
				NodeName:    node.Name,
				Region:      node.Region,
				Score:       score,
				FreeRatio:   free,
				OnlineRate:  online,
				UpBandwidth: bw,
				SameRegion:  node.Region == pref,
			})
		}
		// 排序
		for i := range candidates {
			for j := i + 1; j < len(candidates); j++ {
				if candidates[j].Score > candidates[i].Score {
					candidates[i], candidates[j] = candidates[j], candidates[i]
				}
			}
		}
		// 选 1~2 个
		pickN := 1
		if r.Float64() > 0.5 {
			pickN = 2
		}
		if pickN > len(candidates) {
			pickN = len(candidates)
		}
		picks := make([]model.ScoreEntry, 0, pickN)
		for j := 0; j < pickN; j++ {
			candidates[j].Picked = true
			candidates[j].Reason = "高分命中"
			picks = append(picks, candidates[j])
		}
		skipped := make([]model.ScoreEntry, 0, len(candidates)-pickN)
		reasonCnt := map[string]int{}
		for j := pickN; j < len(candidates); j++ {
			reason := reasons[r.Intn(len(reasons))]
			candidates[j].Picked = false
			candidates[j].Reason = reason
			skipped = append(skipped, candidates[j])
			reasonCnt[reason]++
		}
		pj, _ := json.Marshal(picks)
		sj, _ := json.Marshal(skipped)
		rj, _ := json.Marshal(reasonCnt)
		top := 0.0
		if len(picks) > 0 {
			top = picks[0].Score
		}
		avg := 0.0
		for _, c := range candidates {
			avg += c.Score
		}
		if len(candidates) > 0 {
			avg = avg / float64(len(candidates))
		}
		result := "ok"
		if pickN == 0 {
			result = "failed"
		}
		ids := make([]string, 0, pickN)
		for _, p := range picks {
			ids = append(ids, p.NodeID)
		}
		// 关联租户
		var tenantID string
		tenants := st.ListTenants()
		if len(tenants) > 0 {
			t := tenants[r.Intn(len(tenants))]
			if t.Active && t.Region == pref {
				tenantID = t.ID
			}
		}
		d := &model.Decision{
			TaskID:       taskID,
			TenantID:     tenantID,
			URL:          "https://cdn.example.com/seed/" + taskID + ".mp4",
			PrefRegion:   pref,
			ReplicasNeed: pickN,
			Candidates:   len(candidates),
			PickedCount:  pickN,
			TopScore:     top,
			AvgScore:     avg,
			ScoreSpread:  top - candidates[len(candidates)-1].Score,
			PicksJSON:    string(pj),
			SkippedJSON:  string(sj),
			PickNodeIDs:  joinIDs(ids),
			SkipReasons:  string(rj),
			Result:       result,
			DurationMs:   int64(r.Intn(50)),
			CreatedAt:    ts,
		}
		if err := st.CreateDecision(d); err == nil {
			created++
		}
	}
	return created
}

func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func joinIDs(ids []string) string {
	out := ""
	for i, id := range ids {
		if i > 0 {
			out += ","
		}
		out += id
	}
	return out
}

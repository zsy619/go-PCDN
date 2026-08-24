package handler

import (
	"context"
	"encoding/json"
	"strconv"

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

// List 决策列表（分页 + 过滤）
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
	list, total := h.st.ListDecisions(limit, offset, region, taskID)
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
func (h *DecisionHandler) Stats(_ context.Context, c *app.RequestContext) {
	agg := h.st.DecisionStats()
	response.OK(c, agg)
}

// ByNode 节点命中率
func (h *DecisionHandler) ByNode(_ context.Context, c *app.RequestContext) {
	res := h.st.LatestDecisionByNode()
	response.OK(c, res)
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
	return map[string]any{
		"id":            d.ID,
		"task_id":       d.TaskID,
		"url":           d.URL,
		"pref_region":   d.PrefRegion,
		"replicas_need": d.ReplicasNeed,
		"candidates":    d.Candidates,
		"picked_count":  d.PickedCount,
		"top_score":     d.TopScore,
		"avg_score":     d.AvgScore,
		"duration_ms":   d.DurationMs,
		"created_at":    d.CreatedAt,
		"picks":         picks,
		"skipped":       skipped,
	}
}

package handler

import (
	"context"
	"strconv"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gopcdn/backend/internal/pkg/response"
	"github.com/gopcdn/backend/internal/service"
)

// BillingHandler 计费 HTTP 处理器
type BillingHandler struct {
	svc *service.BillingService
}

func NewBillingHandler(svc *service.BillingService) *BillingHandler {
	return &BillingHandler{svc: svc}
}

// Tenants 列出所有租户
// GET /api/v1/billing/tenants
func (h *BillingHandler) Tenants(_ context.Context, c *app.RequestContext) {
	response.OK(c, h.svc.Tenants())
}

// GetTenant 单租户详情
// GET /api/v1/billing/tenant/:id
func (h *BillingHandler) GetTenant(_ context.Context, c *app.RequestContext) {
	id := c.Param("id")
	t := h.svc.GetTenant(id)
	if t == nil {
		response.Err(c, response.CodeNotFound, "tenant not found")
		return
	}
	response.OK(c, t)
}

// UpsertTenant 新增/更新租户
// POST /api/v1/billing/tenant
func (h *BillingHandler) UpsertTenant(_ context.Context, c *app.RequestContext) {
	var t service.Tenant
	if err := c.BindAndValidate(&t); err != nil {
		response.Err(c, response.CodeBadRequest, err.Error())
		return
	}
	if err := h.svc.UpsertTenant(&t); err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	response.OK(c, h.svc.GetTenant(t.ID))
}

// Usage 用量统计
// GET /api/v1/billing/usage
func (h *BillingHandler) Usage(_ context.Context, c *app.RequestContext) {
	response.OK(c, h.svc.Usage())
}

// DailyUsage 每日用量
// GET /api/v1/billing/daily?tenant_id=&days=30
func (h *BillingHandler) DailyUsage(_ context.Context, c *app.RequestContext) {
	tenantID := string(c.Query("tenant_id"))
	days, _ := strconv.Atoi(string(c.Query("days")))
	if days <= 0 {
		days = 30
	}
	response.OK(c, h.svc.DailyUsage(tenantID, days))
}

// Bill 单租户账单（实时计算）
// GET /api/v1/billing/bill/:tenant_id?period=YYYY-MM
func (h *BillingHandler) Bill(_ context.Context, c *app.RequestContext) {
	id := c.Param("tenant_id")
	period := string(c.Query("period"))
	b, err := h.svc.Bill(id, period)
	if err != nil {
		response.Err(c, response.CodeNotFound, err.Error())
		return
	}
	response.OK(c, b)
}

// AllBills 列出已持久化的账单（默认当月）
// GET /api/v1/billing/bills?tenant_id=&period=
func (h *BillingHandler) AllBills(_ context.Context, c *app.RequestContext) {
	tenantID := string(c.Query("tenant_id"))
	period := string(c.Query("period"))
	list, total := h.svc.ListBills(tenantID, period)
	response.OK(c, map[string]any{
		"list":  list,
		"total": total,
	})
}

// HistoryBill 历史账单（从 DB 读）
// GET /api/v1/billing/history/:tenant_id?period=YYYY-MM
func (h *BillingHandler) HistoryBill(_ context.Context, c *app.RequestContext) {
	id := c.Param("tenant_id")
	period := string(c.Query("period"))
	if period == "" {
		period = time.Now().UTC().Format("2006-01")
	}
	b, err := h.svc.HistoryBill(id, period)
	if err != nil {
		response.Err(c, response.CodeNotFound, err.Error())
		return
	}
	response.OK(c, b)
}

// TenantHistory 某租户多个月历史
// GET /api/v1/billing/tenant-history/:tenant_id?months=6
func (h *BillingHandler) TenantHistory(_ context.Context, c *app.RequestContext) {
	id := c.Param("tenant_id")
	months, _ := strconv.Atoi(string(c.Query("months")))
	if months <= 0 {
		months = 6
	}
	response.OK(c, h.svc.HistoryByTenant(id, months))
}

// GenerateBill 触发生成账单（写库）
// POST /api/v1/billing/generate?tenant_id=&period=
func (h *BillingHandler) GenerateBill(_ context.Context, c *app.RequestContext) {
	tenantID := string(c.Query("tenant_id"))
	period := string(c.Query("period"))
	if tenantID == "" {
		response.Err(c, response.CodeBadRequest, "tenant_id required")
		return
	}
	b, err := h.svc.GenerateBill(tenantID, period)
	if err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	response.OK(c, b)
}

// GenerateAll 触发所有租户 + 某月账单
// POST /api/v1/billing/generate-all?period=YYYY-MM
func (h *BillingHandler) GenerateAll(_ context.Context, c *app.RequestContext) {
	period := string(c.Query("period"))
	if period == "" {
		period = time.Now().UTC().Format("2006-01")
	}
	list, err := h.svc.GenerateAllBills([]string{period})
	if err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	response.OK(c, map[string]any{"period": period, "bills": list, "count": len(list)})
}

// MarkPaid 标记支付
// POST /api/v1/billing/mark-paid?tenant_id=&period=
func (h *BillingHandler) MarkPaid(_ context.Context, c *app.RequestContext) {
	tenantID := string(c.Query("tenant_id"))
	period := string(c.Query("period"))
	if tenantID == "" || period == "" {
		response.Err(c, response.CodeBadRequest, "tenant_id and period required")
		return
	}
	if err := h.svc.MarkBillPaid(tenantID, period); err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	response.OK(c, map[string]any{"tenant_id": tenantID, "period": period, "status": "paid"})
}

// SeedBilling 注入/重建 4 租户 + 6 个月历史 + 30 天用量
// POST /api/v1/admin/seed-billing
func (h *BillingHandler) SeedBilling(_ context.Context, c *app.RequestContext) {
	type req struct {
		DailyDays int `json:"daily_days"`
	}
	var r req
	c.BindAndValidate(&r)
	if r.DailyDays <= 0 {
		r.DailyDays = 30
	}
	tenants, bills, err := h.svc.SeedBilling()
	if err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	if err := h.svc.SeedDailyUsage(r.DailyDays); err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	response.OK(c, map[string]any{
		"tenants": tenants,
		"bills":   bills,
		"days":    r.DailyDays,
	})
}

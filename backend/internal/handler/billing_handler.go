package handler

import (
	"context"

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

// Usage 用量统计
// GET /api/v1/billing/usage
func (h *BillingHandler) Usage(_ context.Context, c *app.RequestContext) {
	response.OK(c, h.svc.Usage())
}

// Bill 单租户账单
// GET /api/v1/billing/bill/:tenant_id?period=YYYY-MM
func (h *BillingHandler) Bill(_ context.Context, c *app.RequestContext) {
	id := c.Param("tenant_id")
	period := string(c.Query("period"))
	b, err := h.svc.Bill(id, period)
	if err != nil {
		response.Err(c, response.CodeErr, err.Error())
		return
	}
	response.OK(c, b)
}

// AllBills 所有租户账单
// GET /api/v1/billing/bills?period=YYYY-MM
func (h *BillingHandler) AllBills(_ context.Context, c *app.RequestContext) {
	period := string(c.Query("period"))
	response.OK(c, h.svc.AllBills(period))
}


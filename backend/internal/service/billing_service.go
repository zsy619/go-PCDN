package service

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/gopcdn/backend/internal/model"
	"github.com/gopcdn/backend/internal/store"
)

// Tenant 租户（service 层 DTO）
type Tenant struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Region     string    `json:"region"`
	Plan       string    `json:"plan"`
	MonthlyFee float64   `json:"monthly_fee"`
	PerGBPrice float64   `json:"per_gb_price"`
	PerMbpsDay float64   `json:"per_mbps_day"`
	Contact    string    `json:"contact,omitempty"`
	Active     bool      `json:"active"`
	Notes      string    `json:"notes,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// BillLineItem 账单明细
type BillLineItem struct {
	Kind        string  `json:"kind"`         // monthly_fee / traffic / bandwidth / sla_credit
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	Amount      float64 `json:"amount"`
}

// Bill 单租户账单（含明细 + 折扣 + 状态）
type Bill struct {
	TenantID       string         `json:"tenant_id"`
	TenantName     string         `json:"tenant_name"`
	Period         string         `json:"period"`           // YYYY-MM
	Status         string         `json:"status"`           // pending/paid/overdue
	Items          []BillLineItem `json:"items"`
	MonthlyFee     float64        `json:"monthly_fee"`
	TrafficGB      float64        `json:"traffic_gb"`
	TrafficFee     float64        `json:"traffic_fee"`
	P95Mbps        float64        `json:"p95_mbps"`
	BandwidthFee   float64        `json:"bandwidth_fee"`
	DaysInMonth    int            `json:"days_in_month"`
	TasksTotal     int            `json:"tasks_total"`
	TasksSucceeded int            `json:"tasks_succeeded"`
	SuccessRate    float64        `json:"success_rate"`
	SLA            float64        `json:"sla"`
	Subtotal       float64        `json:"subtotal"`
	DiscountRate   float64        `json:"discount_rate"`    // 0.05
	Discount       float64        `json:"discount"`
	Total          float64        `json:"total"`
	Notes          string         `json:"notes,omitempty"`
	GeneratedAt    time.Time      `json:"generated_at"`
	PaidAt         *time.Time     `json:"paid_at,omitempty"`
}

// UsageStats 租户用量统计
type UsageStats struct {
	TenantID         string  `json:"tenant_id"`
	TenantName       string  `json:"tenant_name"`
	Region           string  `json:"region"`
	Plan             string  `json:"plan"`
	ServedBytes      int64   `json:"served_bytes"`
	ServedGB         float64 `json:"served_gb"`
	TasksTotal       int     `json:"tasks_total"`
	TasksSucceeded   int     `json:"tasks_succeeded"`
	TasksFailed      int     `json:"tasks_failed"`
	SuccessRate      float64 `json:"success_rate"`
	AvgBandwidthMbps float64 `json:"avg_bandwidth_mbps"`
	Active           bool    `json:"active"`
}

// BillingService 计费服务（持久化 + 生成账单）
type BillingService struct {
	st store.Store
}

func NewBillingService(st store.Store) *BillingService {
	return &BillingService{st: st}
}

// === Tenants ===

func (s *BillingService) Tenants() []*Tenant {
	rows := s.st.ListTenants()
	out := make([]*Tenant, 0, len(rows))
	for _, t := range rows {
		out = append(out, tenantFromModel(t))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *BillingService) GetTenant(id string) *Tenant {
	t, ok := s.st.GetTenant(id)
	if !ok {
		return nil
	}
	return tenantFromModel(t)
}

func (s *BillingService) UpsertTenant(t *Tenant) error {
	if t.ID == "" {
		return fmt.Errorf("tenant id required")
	}
	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now().UTC()
	}
	active := true
	if !t.Active && t.MonthlyFee == 0 && t.PerGBPrice == 0 {
		active = false
	}
	mt := &model.Tenant{
		ID:         t.ID,
		Name:       t.Name,
		Region:     t.Region,
		Plan:       t.Plan,
		MonthlyFee: t.MonthlyFee,
		PerGBPrice: t.PerGBPrice,
		PerMbpsDay: t.PerMbpsDay,
		CreatedAt:  t.CreatedAt,
		Notes:      t.Notes,
		Active:     active,
	}
	s.st.UpsertTenant(mt)
	return nil
}

func tenantFromModel(t *model.Tenant) *Tenant {
	return &Tenant{
		ID:         t.ID,
		Name:       t.Name,
		Region:     t.Region,
		Plan:       t.Plan,
		MonthlyFee: t.MonthlyFee,
		PerGBPrice: t.PerGBPrice,
		PerMbpsDay: t.PerMbpsDay,
		Contact:    t.Contact,
		Active:     t.Active,
		Notes:      t.Notes,
		CreatedAt:  t.CreatedAt,
	}
}

// === Usage ===

func (s *BillingService) Usage() []UsageStats {
	tenants := s.Tenants()
	tasks := s.st.ListTasks()
	nodes := s.st.ListNodes()

	var totalBW float64
	var onlineN int
	for _, n := range nodes {
		if n.Status == model.NodeOnline {
			totalBW += n.UpBandwidthMbps
			onlineN++
		}
	}
	avgBW := 0.0
	if onlineN > 0 {
		avgBW = totalBW / float64(onlineN)
	}

	type acc struct {
		bytes int64
		total int
		succ  int
		fail  int
	}
	regionAcc := map[string]*acc{}
	for _, t := range tasks {
		a, ok := regionAcc[t.PrefRegion]
		if !ok {
			a = &acc{}
			regionAcc[t.PrefRegion] = a
		}
		a.bytes += t.Bytes
		a.total++
		switch t.Status {
		case model.TaskSucceeded:
			a.succ++
		case model.TaskFailed:
			a.fail++
		}
	}

	out := make([]UsageStats, 0, len(tenants))
	for _, t := range tenants {
		stats := UsageStats{TenantID: t.ID, TenantName: t.Name, Region: t.Region, Plan: t.Plan, Active: t.Active}
		a, ok := regionAcc[t.Region]
		if ok {
			stats.ServedBytes = a.bytes
			stats.ServedGB = round2(float64(a.bytes) / (1024 * 1024 * 1024))
			stats.TasksTotal = a.total
			stats.TasksSucceeded = a.succ
			stats.TasksFailed = a.fail
			if a.total > 0 {
				stats.SuccessRate = round2(float64(a.succ) / float64(a.total) * 100)
			}
		}
		stats.AvgBandwidthMbps = round2(avgBW)
		out = append(out, stats)
	}
	return out
}

// === Daily Usage（持久化）===

func (s *BillingService) DailyUsage(tenantID string, days int) []*model.DailyUsage {
	list, err := s.st.ListDailyUsage(tenantID, days)
	if err != nil {
		return nil
	}
	return list
}

// === Bill 计算/生成 ===

// Bill 根据实时数据计算单租户账单（不写库）
func (s *BillingService) Bill(tenantID, period string) (*Bill, error) {
	t := s.GetTenant(tenantID)
	if t == nil {
		return nil, &BizErr{msg: "tenant not found"}
	}
	if period == "" {
		period = time.Now().UTC().Format("2006-01")
	}
	tm, err := time.Parse("2006-01", period)
	if err != nil {
		return nil, &BizErr{msg: "invalid period, use YYYY-MM"}
	}
	monthStart := tm
	monthEnd := tm.AddDate(0, 1, 0)
	daysInMonth := int(math.Round(monthEnd.Sub(monthStart).Hours() / 24))

	tasks := s.st.ListTasks()
	var bytes int64
	var taskTotal, taskSucc int
	bwSamples := []float64{}
	for _, t2 := range tasks {
		created := t2.CreatedAt
		if created.Before(monthStart) || !created.Before(monthEnd) {
			continue
		}
		if t2.PrefRegion != t.Region {
			continue
		}
		bytes += t2.Bytes
		taskTotal++
		if t2.Status == model.TaskSucceeded {
			taskSucc++
		}
		if t2.Bytes > 0 {
			bwSamples = append(bwSamples, float64(t2.Bytes)/(3600.0*1024*1024)*8.0)
		}
	}
	gb := round2(float64(bytes) / (1024 * 1024 * 1024))
	trafficFee := round2(gb * t.PerGBPrice)

	nodes := s.st.ListNodes()
	var totalBW float64
	var onlineN int
	for _, n := range nodes {
		if n.Status == model.NodeOnline {
			totalBW += n.UpBandwidthMbps
			onlineN++
		}
	}
	avgBW := 0.0
	if onlineN > 0 {
		avgBW = totalBW / float64(onlineN)
	}
	p95BW := percentile(bwSamples, 0.95)
	if avgBW > p95BW {
		p95BW = avgBW
	}
	bandwidthFee := round2(p95BW * t.PerMbpsDay * float64(daysInMonth))

	sla := 100.0
	if taskTotal > 0 {
		sla = round2(float64(taskSucc) / float64(taskTotal) * 100)
	}
	monthly := t.MonthlyFee
	subtotal := round2(monthly + trafficFee + bandwidthFee)

	// SLA 折扣：>99.5% → 5%，>98% → 2%，<95% → 信用 1%
	discount := 0.0
	discountRate := 0.0
	items := []BillLineItem{
		{Kind: "monthly_fee", Description: fmt.Sprintf("包月费（%s 套餐）", t.Plan), Quantity: 1, UnitPrice: monthly, Amount: monthly},
		{Kind: "traffic", Description: fmt.Sprintf("流量（%.2f GB × ¥%.3f/GB）", gb, t.PerGBPrice), Quantity: gb, UnitPrice: t.PerGBPrice, Amount: trafficFee},
		{Kind: "bandwidth", Description: fmt.Sprintf("P95 上行带宽（%.1f Mbps × %d 天 × ¥%.3f/Mbps·天）", p95BW, daysInMonth, t.PerMbpsDay), Quantity: p95BW, UnitPrice: t.PerMbpsDay * float64(daysInMonth), Amount: bandwidthFee},
	}
	if sla >= 99.5 {
		discountRate = 0.05
		discount = round2(subtotal * 0.05)
		items = append(items, BillLineItem{Kind: "discount", Description: "SLA 优秀折扣（≥99.5%）", Quantity: 1, UnitPrice: -discount, Amount: -discount})
	} else if sla >= 98.0 {
		discountRate = 0.02
		discount = round2(subtotal * 0.02)
		items = append(items, BillLineItem{Kind: "discount", Description: "SLA 良好折扣（≥98%）", Quantity: 1, UnitPrice: -discount, Amount: -discount})
	}
	total := round2(subtotal - discount)

	return &Bill{
		TenantID:       t.ID,
		TenantName:     t.Name,
		Period:         period,
		Status:         "pending",
		Items:          items,
		MonthlyFee:     monthly,
		TrafficGB:      gb,
		TrafficFee:     trafficFee,
		P95Mbps:        round2(p95BW),
		BandwidthFee:   bandwidthFee,
		DaysInMonth:    daysInMonth,
		TasksTotal:     taskTotal,
		TasksSucceeded: taskSucc,
		SuccessRate:    sla,
		SLA:            sla,
		Subtotal:       subtotal,
		DiscountRate:   discountRate,
		Discount:       discount,
		Total:          total,
		GeneratedAt:    time.Now().UTC(),
	}, nil
}

// GenerateBill 生成并持久化账单（按 tenant + period）
func (s *BillingService) GenerateBill(tenantID, period string) (*Bill, error) {
	bill, err := s.Bill(tenantID, period)
	if err != nil {
		return nil, err
	}
	itemsJSON, _ := json.Marshal(bill.Items)
	rec := &model.Bill{
		TenantID:       bill.TenantID,
		Period:         bill.Period,
		Status:         bill.Status,
		MonthlyFee:     bill.MonthlyFee,
		TrafficGB:      bill.TrafficGB,
		TrafficFee:     bill.TrafficFee,
		P95Mbps:        bill.P95Mbps,
		BandwidthFee:   bill.BandwidthFee,
		DaysInMonth:    bill.DaysInMonth,
		TasksTotal:     bill.TasksTotal,
		TasksSucceeded: bill.TasksSucceeded,
		SuccessRate:    bill.SuccessRate,
		SLA:            bill.SLA,
		Subtotal:       bill.Subtotal,
		DiscountRate:   bill.DiscountRate,
		Discount:       bill.Discount,
		Total:          bill.Total,
		ItemsJSON:      string(itemsJSON),
		GeneratedAt:    bill.GeneratedAt,
	}
	if err := s.st.UpsertBill(rec); err != nil {
		return nil, err
	}
	return bill, nil
}

// GenerateAllBills 生成所有租户 + 多个历史月份的账单（用于 seed）
func (s *BillingService) GenerateAllBills(periods []string) ([]*Bill, error) {
	tenants := s.Tenants()
	out := []*Bill{}
	for _, t := range tenants {
		if !t.Active {
			continue
		}
		for _, p := range periods {
			b, err := s.GenerateBill(t.ID, p)
			if err != nil {
				continue
			}
			out = append(out, b)
		}
	}
	return out, nil
}

// MarkBillPaid 标记为已支付
func (s *BillingService) MarkBillPaid(tenantID, period string) error {
	return s.st.MarkBillPaid(tenantID, period)
}

// HistoryBill 从数据库读取（已持久化的）
func (s *BillingService) HistoryBill(tenantID, period string) (*Bill, error) {
	rec, ok := s.st.GetBill(tenantID, period)
	if !ok {
		return nil, &BizErr{msg: "bill not found"}
	}
	t := s.GetTenant(tenantID)
	tn := ""
	if t != nil {
		tn = t.Name
	}
	var items []BillLineItem
	_ = json.Unmarshal([]byte(rec.ItemsJSON), &items)
	if items == nil {
		items = []BillLineItem{}
	}
	return &Bill{
		TenantID:       rec.TenantID,
		TenantName:     tn,
		Period:         rec.Period,
		Status:         rec.Status,
		Items:          items,
		MonthlyFee:     rec.MonthlyFee,
		TrafficGB:      rec.TrafficGB,
		TrafficFee:     rec.TrafficFee,
		P95Mbps:        rec.P95Mbps,
		BandwidthFee:   rec.BandwidthFee,
		DaysInMonth:    rec.DaysInMonth,
		TasksTotal:     rec.TasksTotal,
		TasksSucceeded: rec.TasksSucceeded,
		SuccessRate:    rec.SuccessRate,
		SLA:            rec.SLA,
		Subtotal:       rec.Subtotal,
		DiscountRate:   rec.DiscountRate,
		Discount:       rec.Discount,
		Total:          rec.Total,
		Notes:          rec.Notes,
		GeneratedAt:    rec.GeneratedAt,
		PaidAt:         rec.PaidAt,
	}, nil
}

// ListBills 列出账单（从 DB）
func (s *BillingService) ListBills(tenantID, period string) ([]*Bill, int64) {
	recs, total := s.st.ListBills(tenantID, period)
	tenants := s.Tenants()
	tnMap := map[string]string{}
	for _, t := range tenants {
		tnMap[t.ID] = t.Name
	}
	out := make([]*Bill, 0, len(recs))
	for _, r := range recs {
		var items []BillLineItem
		_ = json.Unmarshal([]byte(r.ItemsJSON), &items)
		if items == nil {
			items = []BillLineItem{}
		}
		out = append(out, &Bill{
			TenantID:       r.TenantID,
			TenantName:     tnMap[r.TenantID],
			Period:         r.Period,
			Status:         r.Status,
			Items:          items,
			MonthlyFee:     r.MonthlyFee,
			TrafficGB:      r.TrafficGB,
			TrafficFee:     r.TrafficFee,
			P95Mbps:        r.P95Mbps,
			BandwidthFee:   r.BandwidthFee,
			DaysInMonth:    r.DaysInMonth,
			TasksTotal:     r.TasksTotal,
			TasksSucceeded: r.TasksSucceeded,
			SuccessRate:    r.SuccessRate,
			SLA:            r.SLA,
			Subtotal:       r.Subtotal,
			DiscountRate:   r.DiscountRate,
			Discount:       r.Discount,
			Total:          r.Total,
			Notes:          r.Notes,
			GeneratedAt:    r.GeneratedAt,
			PaidAt:         r.PaidAt,
		})
	}
	return out, total
}

// HistoryByTenant 某租户多个月账单
func (s *BillingService) HistoryByTenant(tenantID string, months int) []*Bill {
	if months <= 0 || months > 24 {
		months = 6
	}
	out := []*Bill{}
	now := time.Now().UTC()
	for i := 0; i < months; i++ {
		p := now.AddDate(0, -i, 0).Format("2006-01")
		b, err := s.HistoryBill(tenantID, p)
		if err == nil {
			out = append(out, b)
		}
	}
	for i := 0; i < len(out) - 1; i++ {
		for j := i + 1; j < len(out); j++ {
			if out[i].Period > out[j].Period {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// === Test data seed ===

// SeedBilling 生成 6 个月历史 + 当月测试数据
func (s *BillingService) SeedBilling() (tenants []*Tenant, bills []*Bill, err error) {
	now := time.Now().UTC()
	// 默认 3 个租户
	defaults := []*model.Tenant{
		{ID: "tenant-1", Name: "抖音 CDN", Region: "cn-east", Plan: "pro", MonthlyFee: 999, PerGBPrice: 0.5, PerMbpsDay: 0.05, Contact: "ops@douyin.example", Active: true, CreatedAt: now, Notes: "战略客户，年框协议"},
		{ID: "tenant-2", Name: "B 站直播", Region: "cn-south", Plan: "pro", MonthlyFee: 999, PerGBPrice: 0.4, PerMbpsDay: 0.05, Contact: "cdn@bilibili.example", Active: true, CreatedAt: now, Notes: "直播流量大"},
		{ID: "tenant-3", Name: "国际版 TikTok", Region: "global", Plan: "enterprise", MonthlyFee: 4999, PerGBPrice: 0.8, PerMbpsDay: 0.1, Contact: "global@tiktok.example", Active: true, CreatedAt: now, Notes: "全球分发"},
		{ID: "tenant-4", Name: "快手极速版", Region: "cn-north", Plan: "pro", MonthlyFee: 799, PerGBPrice: 0.45, PerMbpsDay: 0.06, Contact: "infra@kuaishou.example", Active: true, CreatedAt: now, Notes: "短视频点播"},
	}
	for _, t := range defaults {
		s.st.UpsertTenant(t)
	}

	// 生成 6 个月（含当月）账单
	periods := []string{}
	for i := 5; i >= 0; i-- {
		periods = append(periods, now.AddDate(0, -i, 0).Format("2006-01"))
	}
	generated, _ := s.GenerateAllBills(periods)

	// 模拟前几个月已支付
	if len(generated) >= len(defaults) {
		for _, b := range generated[:len(generated)-len(defaults)] {
			_ = s.st.MarkBillPaid(b.TenantID, b.Period)
		}
	}

	tList := s.Tenants()
	return tList, generated, nil
}

// SeedDailyUsage 注入最近 30 天的用量
func (s *BillingService) SeedDailyUsage(days int) error {
	if days <= 0 {
		days = 30
	}
	tList := s.Tenants()
	if len(tList) == 0 {
		return fmt.Errorf("no tenants, run seed-billing first")
	}
	now := time.Now().UTC()
	rnd := func(seed int64) float64 {
		x := seed % 997
		return float64(x%100) / 100.0
	}
	for i := 0; i < days; i++ {
		date := now.AddDate(0, 0, -i).Format("2006-01-02")
		for idx, t := range tList {
			baseBytes := int64(2 * 1024 * 1024 * 1024) // 2GB/day base
			baseBytes += int64(float64(baseBytes) * (0.5 + rnd(int64(i)*7+int64(idx)+1)))
			total := 80 + int(rnd(int64(i)*3+int64(idx)+5)*20)
			succ := int(float64(total) * (0.85 + rnd(int64(i)*11+int64(idx)+1)*0.14))
			bw := 50.0 + rnd(int64(i)*13+int64(idx))*200
			u := &model.DailyUsage{
				TenantID:       t.ID,
				Date:           date,
				ServedBytes:    baseBytes,
				ServedGB:       round2(float64(baseBytes) / (1024 * 1024 * 1024)),
				TasksTotal:     total,
				TasksSucceeded: succ,
				BandwidthMbps:  round2(bw),
				CreatedAt:      now,
			}
			if err := s.st.UpsertDailyUsage(u); err != nil {
				return err
			}
		}
	}
	return nil
}

// === Helpers ===

func round2(v float64) float64 { return math.Round(v*100) / 100 }


func percentile(samples []float64, p float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	cp := make([]float64, len(samples))
	copy(cp, samples)
	sort.Float64s(cp)
	idx := int(float64(len(cp)-1) * p)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}

// 防止 strings 包未使用
var _ = strings.HasPrefix

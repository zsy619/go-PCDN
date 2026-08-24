package service

import (
	"math"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/gopcdn/backend/internal/model"
	"github.com/gopcdn/backend/internal/store"
)

// Tenant 租户
type Tenant struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Region     string    `json:"region"`
	Plan       string    `json:"plan"`
	MonthlyFee float64   `json:"monthly_fee"`
	PerGBPrice float64   `json:"per_gb_price"`
	PerMbpsDay float64   `json:"per_mbps_day"`
	CreatedAt  time.Time `json:"created_at"`
}

// BillLineItem 账单明细
type BillLineItem struct {
	Kind        string  `json:"kind"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	Amount      float64 `json:"amount"`
}

// Bill 单租户账单
type Bill struct {
	TenantID    string         `json:"tenant_id"`
	TenantName  string         `json:"tenant_name"`
	Period      string         `json:"period"`
	Items       []BillLineItem `json:"items"`
	Subtotal    float64        `json:"subtotal"`
	Discount    float64        `json:"discount"`
	Total       float64        `json:"total"`
	GeneratedAt time.Time      `json:"generated_at"`
}

// UsageStats 租户用量统计
type UsageStats struct {
	TenantID         string  `json:"tenant_id"`
	TenantName       string  `json:"tenant_name"`
	Region           string  `json:"region"`
	ServedBytes      int64   `json:"served_bytes"`
	ServedGB         float64 `json:"served_gb"`
	TasksTotal       int     `json:"tasks_total"`
	TasksSucceeded   int     `json:"tasks_succeeded"`
	SuccessRate      float64 `json:"success_rate"`
	AvgBandwidthMbps float64 `json:"avg_bandwidth_mbps"`
}

// BillingService 计费服务
type BillingService struct {
	st      store.Store
	mu      sync.RWMutex
	tenants map[string]*Tenant
}

func NewBillingService(st store.Store) *BillingService {
	now := time.Now().UTC()
	return &BillingService{
		st: st,
		tenants: map[string]*Tenant{
			"tenant-1": {ID: "tenant-1", Name: "抖音 CDN", Region: "cn-east", Plan: "pro", MonthlyFee: 999, PerGBPrice: 0.5, PerMbpsDay: 0.05, CreatedAt: now},
			"tenant-2": {ID: "tenant-2", Name: "B 站直播", Region: "cn-south", Plan: "pro", MonthlyFee: 999, PerGBPrice: 0.4, PerMbpsDay: 0.05, CreatedAt: now},
			"tenant-3": {ID: "tenant-3", Name: "国际版 TikTok", Region: "global", Plan: "enterprise", MonthlyFee: 4999, PerGBPrice: 0.8, PerMbpsDay: 0.1, CreatedAt: now},
		},
	}
}

func (s *BillingService) Tenants() []*Tenant {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Tenant, 0, len(s.tenants))
	for _, t := range s.tenants {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *BillingService) GetTenant(id string) *Tenant {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tenants[id]
}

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
		if t.Status == model.TaskSucceeded {
			a.succ++
		}
	}

	out := make([]UsageStats, 0, len(tenants))
	for _, t := range tenants {
		a, ok := regionAcc[t.Region]
		stats := UsageStats{TenantID: t.ID, TenantName: t.Name, Region: t.Region}
		if ok {
			stats.ServedBytes = a.bytes
			stats.ServedGB = round2(float64(a.bytes) / (1024 * 1024 * 1024))
			stats.TasksTotal = a.total
			stats.TasksSucceeded = a.succ
			if a.total > 0 {
				stats.SuccessRate = round2(float64(a.succ) / float64(a.total) * 100)
			}
		}
		stats.AvgBandwidthMbps = round2(avgBW)
		out = append(out, stats)
	}
	return out
}

func (s *BillingService) Bill(tenantID string, period string) (*Bill, error) {
	s.mu.RLock()
	t, ok := s.tenants[tenantID]
	s.mu.RUnlock()
	if !ok {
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
	daysInMonth := monthEnd.Sub(monthStart).Hours() / 24

	tasks := s.st.ListTasks()
	var bytes int64
	var taskTotal, taskSucc int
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
	}
	gb := round2(float64(bytes) / (1024 * 1024 * 1024))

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
	p95BW := avgBW * 1.2

	items := []BillLineItem{}
	if t.MonthlyFee > 0 {
		items = append(items, BillLineItem{
			Kind: "monthly", Description: "包月服务费(" + t.Plan + ")",
			Quantity: 1, UnitPrice: t.MonthlyFee, Amount: t.MonthlyFee,
		})
	}
	if gb > 0 {
		items = append(items, BillLineItem{
			Kind: "traffic", Description: "下行流量",
			Quantity: gb, UnitPrice: t.PerGBPrice, Amount: round2(gb * t.PerGBPrice),
		})
	}
	if p95BW > 0 {
		bwAmount := round2(p95BW * t.PerMbpsDay * daysInMonth)
		desc := "P95 上行带宽(" + strconv.FormatFloat(round2(p95BW), 'f', 2, 64) + " Mbps x " + strconv.FormatFloat(daysInMonth, 'f', 0, 64) + " 天)"
		items = append(items, BillLineItem{
			Kind: "p95_bandwidth", Description: desc,
			Quantity:  round2(p95BW * daysInMonth),
			UnitPrice: t.PerMbpsDay, Amount: bwAmount,
		})
	}

	subtotal := 0.0
	for _, it := range items {
		subtotal += it.Amount
	}
	discount := 0.0
	if taskTotal > 0 && float64(taskSucc)/float64(taskTotal) > 0.95 {
		discount = round2(subtotal * 0.05)
	}
	total := math.Round((subtotal-discount)*100) / 100

	return &Bill{
		TenantID: t.ID, TenantName: t.Name, Period: period,
		Items: items, Subtotal: round2(subtotal), Discount: discount, Total: total,
		GeneratedAt: time.Now().UTC(),
	}, nil
}

func (s *BillingService) AllBills(period string) []*Bill {
	out := []*Bill{}
	for _, t := range s.Tenants() {
		if b, err := s.Bill(t.ID, period); err == nil {
			out = append(out, b)
		}
	}
	return out
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }


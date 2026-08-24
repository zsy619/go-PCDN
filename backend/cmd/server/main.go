package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cloudwego/hertz/pkg/app/server"
	"go.uber.org/zap"

	"github.com/gopcdn/backend/internal/config"
	"github.com/gopcdn/backend/internal/handler"
	"github.com/gopcdn/backend/internal/model"
	"github.com/gopcdn/backend/internal/pkg/logger"
	"github.com/gopcdn/backend/internal/router"
	"github.com/gopcdn/backend/internal/scheduler"
	"github.com/gopcdn/backend/internal/service"
	"github.com/gopcdn/backend/internal/store"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.LogLevel)
	defer logger.Sync()

	logger.L.Info("PCDN control plane starting",
		zap.String("addr", cfg.Addr),
		zap.String("db", cfg.DBDriver),
		zap.String("db_dsn", cfg.DBDSN),
		zap.String("db_prefix", cfg.DBTablePrefix),
	)

	// === 初始化 GORM 存储（自动建表 + AutoMigrate） ===
	gs, err := store.NewGormStore(cfg.DBDriver, cfg.DBDSN, cfg.DBTablePrefix, cfg.DBLog)
	if err != nil {
		logger.L.Fatal("gorm init failed", zap.Error(err))
	}
	var st store.Store = gs

	// === 启动时幂等写入默认租户 ===
	seedTenants(st)

	// 业务服务
	nodeSvc := service.NewNodeService(st, cfg.HeartbeatTTL)
	taskSvc := service.NewTaskService(st)
	billSvc := service.NewBillingService(st)

	// HTTP 处理器
	nh := handler.NewNodeHandler(nodeSvc, st)
	th := handler.NewTaskHandler(taskSvc, gs)
	sh := handler.NewStatsHandler(st, nil) // 占位，启动后注入
	bh := handler.NewBillingHandler(billSvc)
	dh := handler.NewDecisionHandler(st)

	// Hertz
	h := server.Default(server.WithHostPorts(cfg.Addr))
	router.Register(h, cfg, nh, th, sh, bh, dh)

	// 调度器
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sched := scheduler.New(st, cfg.SchedulerTickInterval, cfg.SchedulerBatchSize, cfg.SchedulerPickTopK, st.CountActiveAssignmentsForNode)
	sh.SetScheduler(sched)
	go sched.Start(ctx)

	// 离线扫描 + 节点指标采样
	go func() {
		t := time.NewTicker(cfg.HeartbeatInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				n := nodeSvc.SweepOffline()
				if n > 0 {
					logger.L.Info("sweep offline", zap.Int("count", n))
				}
				// 采样节点指标写入 cdn_node_metrics（每 5s）
				for _, no := range st.ListNodes() {
					if no.Status != model.NodeOnline {
						continue
					}
					gs.InsertNodeMetric(&model.NodeMetric{
						NodeID:  no.ID,
						CPU:     no.CPUPercent,
						Mem:     no.MemPercent,
						UpBW:    no.UpBandwidthMbps,
						Served:  no.ServedBytes,
						ActiveN: st.CountActiveAssignmentsForNode(no.ID),
					})
				}
			}
		}
	}()

	// 决策小时分桶回填（每 5 分钟滚动过去 48 小时）
	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		refillAssignmentBuckets(gs)
		refillDecisionBuckets(gs)
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				refillAssignmentBuckets(gs)
		refillDecisionBuckets(gs)
			}
		}
	}()

	// 优雅退出
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		logger.L.Info("shutdown requested")
		sched.Stop()
		cancel()
		_ = h.Shutdown(context.Background())
		fmt.Println("bye")
		os.Exit(0)
	}()

	if err := h.Run(); err != nil {
		logger.L.Fatal("hertz run failed", zap.Error(err))
	}
}

// seedTenants 启动时幂等写入默认租户
func seedTenants(st store.Store) {
	existing := st.ListTenants()
	have := map[string]bool{}
	for _, t := range existing {
		have[t.ID] = true
	}
	now := time.Now().UTC()
	defaults := []model.Tenant{
		{ID: "tenant-1", Name: "抖音 CDN", Region: "cn-east", Plan: "pro", MonthlyFee: 999, PerGBPrice: 0.5, PerMbpsDay: 0.05, CreatedAt: now},
		{ID: "tenant-2", Name: "B 站直播", Region: "cn-south", Plan: "pro", MonthlyFee: 999, PerGBPrice: 0.4, PerMbpsDay: 0.05, CreatedAt: now},
		{ID: "tenant-3", Name: "国际版 TikTok", Region: "global", Plan: "enterprise", MonthlyFee: 4999, PerGBPrice: 0.8, PerMbpsDay: 0.1, CreatedAt: now},
	}
	for i := range defaults {
		if !have[defaults[i].ID] {
			st.UpsertTenant(&defaults[i])
		}
	}
}



// refillDecisionBuckets 按小时分桶聚合过去 48h 的决策，写入 cdn_decision_buckets
func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func refillDecisionBuckets(gs *store.GormStore) {
	rawDB := gs.RawDB()
	from := time.Now().UTC().Add(-48 * time.Hour)
	// 删旧
	rawDB.Exec("DELETE FROM cdn_decision_buckets WHERE bucket >= ?", from.UTC().Format("2006010215"))
	// 拉取
	type row struct {
		ID         uint64
		Bucket     string
		Result     string
		TopScore   float64
		PickedCnt  int
		Candidates int
		Region     string
	}
	var rows []row
	rawDB.Table("cdn_decisions").
		Select("id, DATE_FORMAT(created_at, '%Y%m%d%H') AS bucket, result, top_score, picked_count AS picked_cnt, candidates, pref_region AS region").
		Where("created_at >= ?", from).
		Scan(&rows)
	bucket := map[string]*model.DecisionBucket{}
	for _, r := range rows {
		b, ok := bucket[r.Bucket]
		if !ok {
			b = &model.DecisionBucket{Bucket: r.Bucket, ByRegionJSON: "{}"}
			bucket[r.Bucket] = b
		}
		b.Total++
		if r.Result == "ok" { b.Succeeded++ }
		b.AvgTopScore += r.TopScore
		b.AvgCandidates += float64(r.Candidates)
		b.AvgPicked += float64(r.PickedCnt)
		// 地域分布
		var byRegion map[string]int
		_ = json.Unmarshal([]byte(b.ByRegionJSON), &byRegion)
		if byRegion == nil { byRegion = map[string]int{} }
		byRegion[r.Region]++
		b.ByRegionJSON = string(mustJSON(byRegion))
	}
	for _, b := range bucket {
		if b.Total > 0 {
			b.AvgTopScore /= float64(b.Total)
			b.AvgCandidates /= float64(b.Total)
			b.AvgPicked /= float64(b.Total)
		}
		_ = gs.UpsertDecisionBucket(b)
	}
}


// refillAssignmentBuckets 按小时分桶聚合节点的 Assignment，写入 cdn_assignment_buckets
func refillAssignmentBuckets(gs *store.GormStore) {
	rawDB := gs.RawDB()
	from := time.Now().UTC().Add(-48 * time.Hour)
	rawDB.Exec("DELETE FROM cdn_assignment_buckets WHERE bucket >= ?", from.UTC().Format("2006010215"))
	type row struct {
		NodeID     string
		Bucket     string
		Status     string
		Duration   int64
		Bytes      int64
	}
	var rows []row
	rawDB.Table("cdn_assignments").
		Select("node_id AS node_id, DATE_FORMAT(created_at, '%Y%m%d%H') AS bucket, status, duration_ms AS duration, reported_bytes AS bytes").
		Where("created_at >= ?", from).
		Scan(&rows)
	bk := map[string]*model.AssignmentBucket{}
	for _, r := range rows {
		k := r.NodeID + "|" + r.Bucket
		b, ok := bk[k]
		if !ok {
			b = &model.AssignmentBucket{NodeID: r.NodeID, Bucket: r.Bucket}
			bk[k] = b
		}
		b.Total++
		switch model.AssignmentStatus(r.Status) {
		case model.AsgnDone: b.Succeeded++
		case model.AsgnFailed: b.Failed++
		}
		if r.Duration > 0 { b.AvgDurationMs += float64(r.Duration) }
		b.Bytes += r.Bytes
	}
	for _, b := range bk {
		if b.Total > 0 { b.AvgDurationMs /= float64(b.Total) }
		_ = gs.UpsertAssignmentBucket(b)
	}
}

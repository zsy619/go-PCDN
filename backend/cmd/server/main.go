package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/gopcdn/backend/internal/config"
	"github.com/gopcdn/backend/internal/handler"
	"github.com/gopcdn/backend/internal/pkg/logger"
	"github.com/gopcdn/backend/internal/router"
	"github.com/gopcdn/backend/internal/scheduler"
	"github.com/gopcdn/backend/internal/service"
	"github.com/gopcdn/backend/internal/store"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.LogLevel)
	defer logger.Sync()

	logger.L.Info("PCDN control plane starting", zap.String("addr", cfg.Addr))

	// 初始化存储（MVP：内存）
	var st store.Store = store.NewMemStore()

	// 业务服务
	nodeSvc := service.NewNodeService(st, cfg.HeartbeatTTL)
	taskSvc := service.NewTaskService(st)

	// HTTP 处理器
	nh := handler.NewNodeHandler(nodeSvc)
	th := handler.NewTaskHandler(taskSvc)
	sh := handler.NewStatsHandler(st, nil) // 占位，启动后注入
	bh := handler.NewBillingHandler(service.NewBillingService(st))

	// Hertz
	h := server.Default(server.WithHostPorts(cfg.Addr))
	router.Register(h, cfg, nh, th, sh, bh)

	// 调度器
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sched := scheduler.New(st, cfg.SchedulerTickInterval, cfg.SchedulerBatchSize, cfg.SchedulerPickTopK, st.CountActiveAssignmentsForNode)
	sh.SetScheduler(sched)
	go sched.Start(ctx)

	// 离线扫描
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

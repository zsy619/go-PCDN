package service

import (
	"os"
	"testing"
	"time"

	"github.com/gopcdn/backend/internal/pkg/logger"
	"github.com/gopcdn/backend/internal/store"
)

func TestMain(m *testing.M) {
	logger.Init("error")
	os.Exit(m.Run())
}

// TestNodeRegisterAndHeartbeat 验证注册+心跳流程
func TestNodeRegisterAndHeartbeat(t *testing.T) {
	st, _ := store.NewGormStore("sqlite", ":memory:", "test_", false)
	svc := NewNodeService(st, 30*time.Second)

	n, err := svc.Register(RegisterReq{Name: "n1", Region: "cn-east", ISP: "telecom", CapacityTotalMB: 4096})
	if err != nil {
		t.Fatalf("register err: %v", err)
	}
	if n.Status != "online" {
		t.Fatalf("expected status online, got %s", n.Status)
	}

	if err := svc.Heartbeat(HeartbeatReq{NodeID: n.ID, CPUPercent: 10, MemPercent: 50, UpBandwidthMbps: 20}); err != nil {
		t.Fatalf("heartbeat err: %v", err)
	}
	n2, _ := st.GetNode(n.ID)
	if n2.HeartbeatCount != 1 {
		t.Fatalf("expected heartbeat_count=1, got %d", n2.HeartbeatCount)
	}
}

// TestSweepOffline 验证心跳超时节点被标记为 offline
func TestSweepOffline(t *testing.T) {
	st, _ := store.NewGormStore("sqlite", ":memory:", "test_", false)
	svc := NewNodeService(st, 1*time.Millisecond)

	n, _ := svc.Register(RegisterReq{Name: "n1", Region: "cn-east", CapacityTotalMB: 1024})
	time.Sleep(10 * time.Millisecond)

	swept := svc.SweepOffline()
	if swept != 1 {
		t.Fatalf("expected swept=1, got %d", swept)
	}
	n2, _ := st.GetNode(n.ID)
	if n2.Status != "offline" {
		t.Fatalf("expected offline, got %s", n2.Status)
	}
}

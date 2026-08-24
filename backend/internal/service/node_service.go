package service

import (
	"time"

	"github.com/gopcdn/backend/internal/model"
	"github.com/gopcdn/backend/internal/pkg/idgen"
	"github.com/gopcdn/backend/internal/pkg/logger"
	"github.com/gopcdn/backend/internal/store"
	"go.uber.org/zap"
)

// NodeService 节点业务
type NodeService struct {
	st store.Store
	heartbeatTTL time.Duration
}

// NewNodeService 创建服务
func NewNodeService(st store.Store, ttl time.Duration) *NodeService {
	return &NodeService{st: st, heartbeatTTL: ttl}
}

// RegisterReq 注册请求
type RegisterReq struct {
	Name string `json:"name"`
	Region string `json:"region"`
	ISP string `json:"isp"`
	Tags []string `json:"tags"`
	CapacityTotalMB int `json:"capacity_total_mb"`
}

// Register 注册节点，返回分配的 ID
func (s *NodeService) Register(req RegisterReq) (*model.Node, error) {
	if req.CapacityTotalMB <= 0 {
		req.CapacityTotalMB = 1024
	}
	if req.Region == "" {
		req.Region = "unknown"
	}
	now := time.Now().UTC()
	n := &model.Node{
		ID: idgen.NewWithPrefix("node"),
		Name: req.Name,
		Region: req.Region,
		ISP: req.ISP,
		Tags: req.Tags,
		Status: model.NodeOnline,
		CapacityTotalMB: req.CapacityTotalMB,
		CapacityUsedMB: 0,
		CPUPercent: 0,
		MemPercent: 0,
		UpBandwidthMbps: 0,
		OnlineRate: 1.0,
		CreatedAt: now,
		LastHeartbeatAt: now,
	}
	s.st.UpsertNode(n)
	logger.L.Info("node registered", zap.String("node", n.ID), zap.String("region", n.Region))
	return n, nil
}

// HeartbeatReq 心跳请求
type HeartbeatReq struct {
	NodeID string `json:"node_id"`
	CPUPercent float64 `json:"cpu_percent"`
	MemPercent float64 `json:"mem_percent"`
	UpBandwidthMbps float64 `json:"up_bw_mbps"`
	CapacityUsedMBDelta int `json:"capacity_used_mb_delta"`
	ServedBytesDelta int64 `json:"served_bytes_delta"`
}

// Heartbeat 处理心跳
func (s *NodeService) Heartbeat(req HeartbeatReq) error {
	n, ok := s.st.GetNode(req.NodeID)
	if !ok {
		return ErrNotFound
	}
	n.CPUPercent = req.CPUPercent
	n.MemPercent = req.MemPercent
	n.UpBandwidthMbps = req.UpBandwidthMbps
	if req.CapacityUsedMBDelta != 0 {
		n.CapacityUsedMB += req.CapacityUsedMBDelta
		if n.CapacityUsedMB < 0 {
			n.CapacityUsedMB = 0
		}
		if n.CapacityUsedMB > n.CapacityTotalMB {
			n.CapacityUsedMB = n.CapacityTotalMB
		}
	}
	n.ServedBytes += req.ServedBytesDelta
	n.HeartbeatCount++
	n.LastHeartbeatAt = time.Now().UTC()
	if n.Status != model.NodeOnline {
		n.Status = model.NodeOnline
	}
	s.st.UpsertNode(n)
	return nil
}

// SweepOffline 扫描并标记离线节点
func (s *NodeService) SweepOffline() int {
	nodes := s.st.ListNodes()
	cutoff := time.Now().UTC().Add(-s.heartbeatTTL)
	swept := 0
	for _, n := range nodes {
		if n.Status == model.NodeOffline {
			continue
		}
		if n.LastHeartbeatAt.Before(cutoff) {
			n.Status = model.NodeOffline
			s.st.UpsertNode(n)
			swept++
		}
	}
	return swept
}

// List 列出节点
func (s *NodeService) List() []*model.Node {
	return s.st.ListNodes()
}

// Get 读取节点
func (s *NodeService) Get(id string) (*model.Node, bool) {
	return s.st.GetNode(id)
}

// Delete 删除节点
func (s *NodeService) Delete(id string) {
	s.st.DeleteNode(id)
}

// ErrNotFound 业务错误
var ErrNotFound = &BizErr{msg: "not found"}

// BizErr 业务错误
type BizErr struct{ msg string }

func (e *BizErr) Error() string { return e.msg }

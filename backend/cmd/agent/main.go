// 命令 demo-agent 是一个可执行的边缘节点 agent（参考实现）。
//
// 用法：
//   go run ./cmd/agent \
//     -server http://127.0.0.1:8888 \
//     -token agent-demo-token \
//     -name node-cn-east-1 \
//     -region cn-east \
//     -isp telecom \
//     -capacity 8192 \
//     -listen :9001 \
//     -lat 31.23 -lng 121.47
//
// 它会做：
//   1) 注册到控制面后端
//   2) 周期性 heartbeat（资源指标）
//   3) 周期性 pull 任务
//   4) 模拟执行任务（pull → cache → serve → done）并回报
//   5) 暴露本地 HTTP /metrics，让前端 Three.js 拉取实时数据
//
// 默认的 5 个测试节点由 scripts/start-agents.sh 启动，监听 9001-9005。

package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"
)

var (
	serverURL = flag.String("server", "http://127.0.0.1:8888", "control plane URL")
	token = flag.String("token", "agent-demo-token", "agent token")
	name = flag.String("name", "demo-node", "node name")
	region = flag.String("region", "cn-east", "region")
	isp = flag.String("isp", "telecom", "ISP")
	capacityMB = flag.Int("capacity", 4096, "capacity MB")
	heartbeatSec = flag.Int("heartbeat", 5, "heartbeat seconds")
	pullSec = flag.Int("pull", 3, "pull interval seconds")
	dryRun = flag.Bool("dry-run", false, "if set, will not actually download URL content")
	listen = flag.String("listen", ":9001", "local metrics HTTP listen addr")
	lat = flag.Float64("lat", 31.23, "geographic latitude (for 3D viz)")
	lng = flag.Float64("lng", 121.47, "geographic longitude (for 3D viz)")
)

type RegisterReq struct {
	Name string `json:"name"`
	Region string `json:"region"`
	ISP string `json:"isp"`
	CapacityTotalMB int `json:"capacity_total_mb"`
}

type RegisterResp struct {
	Code int `json:"code"`
	Msg string `json:"msg"`
	Data struct {
		ID string `json:"id"`
	} `json:"data"`
}

type HeartbeatReq struct {
	NodeID string `json:"node_id"`
	CPUPercent float64 `json:"cpu_percent"`
	MemPercent float64 `json:"mem_percent"`
	UpBandwidthMbps float64 `json:"up_bw_mbps"`
	CapacityUsedMBDelta int `json:"capacity_used_mb_delta"`
	ServedBytesDelta int64 `json:"served_bytes_delta"`
}

type PullReq struct {
	NodeID string `json:"node_id"`
	Max int `json:"max"`
}

type PullItem struct {
	AssignmentID string `json:"assignment_id"`
	TaskID string `json:"task_id"`
	URL string `json:"url"`
	Bytes int64 `json:"bytes"`
	Priority int `json:"priority"`
}

type PullResp struct {
	Data []PullItem `json:"data"`
}

type ReportReq struct {
	AssignmentID string `json:"assignment_id"`
	NodeID string `json:"node_id"`
	Status string `json:"status"`
	Progress int `json:"progress"`
	ReportedBytes int64 `json:"reported_bytes"`
	Error string `json:"error"`
}

type envelope struct {
	Code int `json:"code"`
	Msg string `json:"msg"`
	Data json.RawMessage `json:"data"`
}

// Metrics 本地暴露给前端的实时指标
type Metrics struct {
	NodeID string `json:"node_id"`
	Name string `json:"name"`
	Region string `json:"region"`
	ISP string `json:"isp"`
	Listen string `json:"listen"`
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
	CPUPercent float64 `json:"cpu_percent"`
	MemPercent float64 `json:"mem_percent"`
	UpBandwidthMbps float64 `json:"up_bw_mbps"`
	ServedBytes int64 `json:"served_bytes"`
	HeartbeatCount int `json:"heartbeat_count"`
	ActiveTasks int `json:"active_tasks"`
	LastUpdate string `json:"last_update"`
}

var (
	httpClient = &http.Client{Timeout: 10 * time.Second}
	nodeID string
	servedBytes int64
	servedMu sync.Mutex
	metrics Metrics
	metricsMu sync.RWMutex
	activeTaskCount int
)

func post(path string, body any, out any) error {
	buf, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", *serverURL+path, bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-PCDN-Token", *token)
	resp, err := httpClient.Do(req)
	if err != nil { return err }
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("http %d: %s", resp.StatusCode, string(raw))
	}
	env := envelope{}
	if err := json.Unmarshal(raw, &env); err != nil { return err }
	if env.Code != 0 { return fmt.Errorf("biz code %d: %s", env.Code, env.Msg) }
	if out != nil { return json.Unmarshal(raw, out) }
	return nil
}

func updateMetrics(cpu, mem, upBw float64, servedDelta int64) {
	metricsMu.Lock()
	defer metricsMu.Unlock()
	metrics.NodeID = nodeID
	metrics.Name = *name
	metrics.Region = *region
	metrics.ISP = *isp
	metrics.Listen = *listen
	metrics.Lat = *lat
	metrics.Lng = *lng
	metrics.CPUPercent = cpu
	metrics.MemPercent = mem
	metrics.UpBandwidthMbps = upBw
	metrics.ServedBytes += servedDelta
	metrics.ActiveTasks = activeTaskCount
	metrics.LastUpdate = time.Now().UTC().Format(time.RFC3339)
}

func register() error {
	req := RegisterReq{Name: *name, Region: *region, ISP: *isp, CapacityTotalMB: *capacityMB}
	out := RegisterResp{}
	if err := post("/api/v1/nodes/register", req, &out); err != nil { return err }
	nodeID = out.Data.ID
	fmt.Printf("registered as %s (region=%s isp=%s listen=%s)\n", nodeID, *region, *isp, *listen)
	return nil
}

func heartbeat() {
	if nodeID == "" { return }
	servedMu.Lock()
	delta := servedBytes
	servedBytes = 0
	servedMu.Unlock()
	cpu := math.Max(5, math.Min(95, 30+rand.Float64()*50))
	mem := math.Max(20, math.Min(90, 40+rand.Float64()*40))
	upBw := math.Max(0, 30+rand.Float64()*60)
	req := HeartbeatReq{NodeID: nodeID, CPUPercent: cpu, MemPercent: mem, UpBandwidthMbps: upBw, ServedBytesDelta: delta}
	if err := post("/api/v1/nodes/heartbeat", req, nil); err != nil {
		fmt.Fprintf(os.Stderr, "heartbeat err: %v\n", err)
	}
	updateMetrics(cpu, mem, upBw, delta)
}

func pull() []PullItem {
	if nodeID == "" { return nil }
	req := PullReq{NodeID: nodeID, Max: 5}
	out := PullResp{}
	if err := post("/api/v1/agent/pull", req, &out); err != nil {
		fmt.Fprintf(os.Stderr, "pull err: %v\n", err)
		return nil
	}
	return out.Data
}

func report(asgID string, status string, progress int, bytes int64, errMsg string) {
	req := ReportReq{AssignmentID: asgID, NodeID: nodeID, Status: status, Progress: progress, ReportedBytes: bytes, Error: errMsg}
	if err := post("/api/v1/agent/report", req, nil); err != nil {
		fmt.Fprintf(os.Stderr, "report err: %v\n", err)
	}
}

func execute(item PullItem) {
	activeTaskCount++
	defer func() { activeTaskCount-- }()
	fmt.Printf("[%s] executing %s url=%s\n", *name, item.AssignmentID, item.URL)
	report(item.AssignmentID, "pulling", 10, 0, "")
	time.Sleep(time.Duration(500+rand.Intn(1000)) * time.Millisecond)
	if !*dryRun && item.URL != "" {
		resp, err := httpClient.Get(item.URL)
		if err != nil {
			report(item.AssignmentID, "failed", 30, 0, err.Error())
			return
		}
		buf := make([]byte, 32*1024)
		for {
			_, err := resp.Body.Read(buf)
			if err != nil { break }
		}
		resp.Body.Close()
	}
	report(item.AssignmentID, "caching", 50, item.Bytes/2, "")
	time.Sleep(time.Duration(500+rand.Intn(1000)) * time.Millisecond)
	report(item.AssignmentID, "serving", 90, item.Bytes, "")
	addServed := item.Bytes + rand.Int63n(item.Bytes)
	servedMu.Lock()
	servedBytes += addServed
	servedMu.Unlock()
	time.Sleep(time.Duration(200+rand.Intn(500)) * time.Millisecond)
	report(item.AssignmentID, "done", 100, item.Bytes+addServed, "")
	fmt.Printf("[%s] done %s\n", *name, item.AssignmentID)
}

func metricsServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		metricsMu.RLock()
		defer metricsMu.RUnlock()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.Encode(metrics)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	fmt.Printf("[%s] metrics listening on %s\n", *name, *listen)
	if err := http.ListenAndServe(*listen, mux); err != nil {
		fmt.Fprintf(os.Stderr, "metrics server err: %v\n", err)
	}
}

func main() {
	flag.Parse()
	rand.Seed(time.Now().UnixNano())
	go metricsServer()
	for {
		err := register()
		if err == nil { break }
		fmt.Fprintf(os.Stderr, "register failed: %v, retry...\n", err)
		time.Sleep(2 * time.Second)
	}
	tHB := time.NewTicker(time.Duration(*heartbeatSec) * time.Second)
	tPull := time.NewTicker(time.Duration(*pullSec) * time.Second)
	defer tHB.Stop()
	defer tPull.Stop()
	fmt.Println("demo agent running. Ctrl+C to quit.")
	for {
		select {
		case <-tHB.C: heartbeat()
		case <-tPull.C:
			for _, it := range pull() { go execute(it) }
		}
	}
}

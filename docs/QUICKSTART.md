# 快速启动（Quickstart）

## 0. 前置环境

- Go ≥ 1.22（包含 `go mod`）
- Node ≥ 20
- pnpm ≥ 9（也可用 npm/yarn）

macOS 安装示例：
```bash
brew install go node
corepack enable
corepack prepare pnpm@latest --activate
```

## 1. 一键启动（推荐）

```bash
# 进入项目根目录
cd go-PCDN

# 启动后端 + 前端 + demo agent
./scripts/dev.sh
```

输出类似：
```
==> PCDN 一键启动
==> start backend on :8888
==> start frontend on :5173
==> start demo agent
  后端:    http://127.0.0.1:8888
  前端:    http://127.0.0.1:5173
```

停止：
```bash
./scripts/stop.sh
```

## 2. 手动启动

后端：
```bash
cd backend
go mod tidy
go run ./cmd/server
```

前端：
```bash
cd frontend
pnpm install
pnpm dev
```

Demo Agent（可选）：
```bash
cd backend
go run ./cmd/agent -name demo-node -region cn-east
```

## 3. 体验调度闭环

1. 打开前端 <http://127.0.0.1:5173>，进入 Dashboard。
2. 进入「任务调度」→ 「新建任务」：
   - URL: `https://example.com/file.mp4`
   - 大小: `1048576`
   - 期望地域: `cn-east`
   - 副本: `2`
3. 点击创建，调度器会在 ~2s 内分配给在线节点。
4. 节点 agent 会自动 pull → 执行 → 上报 → 完成。
5. 进入任务详情，可看到分配明细与进度。

## 4. 验证 API（curl）

```bash
ADMIN=admin-demo-token
AGENT=agent-demo-token
BASE=http://127.0.0.1:8888

# 健康检查
curl $BASE/healthz

# 注册节点
curl -X POST $BASE/api/v1/nodes/register \
  -H "X-PCDN-Token: $AGENT" -H "Content-Type: application/json" \
  -d '{"name":"node-1","region":"cn-east","isp":"telecom","capacity_total_mb":4096}'

# 心跳
curl -X POST $BASE/api/v1/nodes/heartbeat \
  -H "X-PCDN-Token: $AGENT" -H "Content-Type: application/json" \
  -d '{"node_id":"<NODE_ID>","cpu_percent":12,"mem_percent":40,"up_bw_mbps":20}'

# 创建任务
curl -X POST $BASE/api/v1/tasks \
  -H "X-PCDN-Token: $ADMIN" -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/x.mp4","bytes":1048576,"priority":5,"pref_region":"cn-east","replicas":2}'

# 概览
curl -H "X-PCDN-Token: $ADMIN" $BASE/api/v1/stats/overview
```

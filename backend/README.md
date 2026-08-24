# PCDN Backend (Go + Hertz)

控制面 + 调度器 + RESTful API。

## 快速启动

```bash
# 1. 拉依赖
go mod tidy

# 2. 启动控制面（默认 :8888）
go run ./cmd/server

# 3. 启动一个 demo 节点（新终端）
go run ./cmd/agent -name node-1 -region cn-east
```

## API 概览

所有 admin 接口需要 `X-PCDN-Token: admin-demo-token`，agent 接口需要 `X-PCDN-Token: agent-demo-token`。

| Method | Path | Token | 说明 |
| --- | --- | --- | --- |
| GET | /healthz | 无 | 健康检查 |
| POST | /api/v1/nodes/register | agent | 节点注册 |
| POST | /api/v1/nodes/heartbeat | agent | 心跳 |
| POST | /api/v1/agent/pull | agent | 拉取待执行任务 |
| POST | /api/v1/agent/report | agent | 任务进度回报 |
| GET | /api/v1/nodes | admin | 节点列表 |
| GET | /api/v1/nodes/:id | admin | 节点详情 |
| DELETE | /api/v1/nodes/:id | admin | 删除节点 |
| POST | /api/v1/tasks | admin | 创建任务 |
| GET | /api/v1/tasks | admin | 任务列表 |
| GET | /api/v1/tasks/:id | admin | 任务详情（含 assignments） |
| GET | /api/v1/stats/overview | admin | Dashboard 概览 |

## 代码结构

- `cmd/server` 控制面入口
- `cmd/agent` 边缘节点 demo 客户端
- `internal/config` 配置加载（环境变量）
- `internal/model` 领域模型
- `internal/store` 存储抽象 + 内存实现（M1）
- `internal/service` 业务服务
- `internal/scheduler` 调度核心
- `internal/handler` HTTP handler
- `internal/middleware` 鉴权 / 日志 / Recovery
- `internal/router` 路由注册
- `internal/pkg` 通用工具（logger / response / idgen）

## 环境变量

| 变量 | 默认 | 说明 |
| --- | --- | --- |
| PCDN_ADDR | :8888 | HTTP 监听地址 |
| PCDN_LOG_LEVEL | info | 日志级别 |
| PCDN_HEARTBEAT_TTL | 30s | 心跳超时时间 |
| PCDN_HEARTBEAT_INTERVAL | 5s | 离线扫描间隔 |
| PCDN_SCHEDULER_TICK | 2s | 调度器 tick |
| PCDN_SCHEDULER_BATCH | 32 | 每 tick 最多分配数 |
| PCDN_SCHEDULER_TOPK | 3 | 每个任务最多候选数 |
| PCDN_STORE_PATH | 空 | BoltDB 路径（留空=内存） |
| PCDN_AGENT_TOKEN | agent-demo-token | 节点 token |
| PCDN_ADMIN_TOKEN | admin-demo-token | 运营端 token |
| PCDN_ENABLE_CORS | true | 是否启用 CORS |

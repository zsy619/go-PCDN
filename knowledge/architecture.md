# 系统架构

## 1. 三层模型

```
┌──────────────────────────────────────────────┐
│              运营层 (Operator UI)            │
│   Vue3 + Vite + TS  ← 后端 RESTful API      │
└──────────────────────────────────────────────┘
                  ▲
                  │ HTTP/JSON
                  ▼
┌──────────────────────────────────────────────┐
│            控制面 (Control Plane)            │
│        Go + Hertz + Scheduler + Store        │
│  · 节点管理  · 任务调度  · 状态聚合  · 鉴权  │
└──────────────────────────────────────────────┘
                  ▲
                  │ 注册 / 心跳 / 任务 / 回报
                  ▼
┌──────────────────────────────────────────────┐
│              数据面 (Edge Nodes)             │
│       Node Agent (Go binary, MVP)            │
│  · 拉源  · 缓存  · 服务  · 心跳  · 回报     │
└──────────────────────────────────────────────┘
```

## 2. 领域对象

### Node（边缘节点）
- 字段：`node_id`, `region`, `isp`, `tags`, `status`, `last_heartbeat`, `capacity`, `used`
- 状态：`pending` / `online` / `busy` / `offline` / `banned`
- 派生指标：`online_rate`, `avg_latency_ms`, `fail_rate`

### Task（分发任务）
- 字段：`task_id`, `url`, `bytes`, `priority`, `assignees`, `status`, `created_at`
- 状态：`pending` / `dispatching` / `running` / `succeeded` / `failed` / `canceled`
- 关联：1 个 task 可分发给 N 个 node，每条分配 = 一条 `assignment`

### Assignment（任务分配）
- 字段：`assignment_id`, `task_id`, `node_id`, `status`, `progress`, `reported_bytes`
- 状态：`assigned` / `pulling` / `caching` / `serving` / `done` / `failed`

### Report（节点回报）
- 字段：`node_id`, `ts`, `cpu`, `mem`, `disk_free`, `up_bw_mbps`, `served_bytes_delta`

## 3. 核心 API（MVP）

| Method | Path | 说明 |
| --- | --- | --- |
| POST | /api/v1/nodes/register | 节点注册 |
| POST | /api/v1/nodes/heartbeat | 心跳 + 资源上报 |
| GET  | /api/v1/nodes | 节点列表 |
| GET  | /api/v1/nodes/:id | 节点详情 |
| POST | /api/v1/tasks | 创建任务（运营端） |
| GET  | /api/v1/tasks | 任务列表 |
| GET  | /api/v1/tasks/:id | 任务详情 |
| POST | /api/v1/agent/pull | 节点拉取待执行任务 |
| POST | /api/v1/agent/report | 节点回报任务进度 |
| GET  | /api/v1/stats/overview | Dashboard 概览 |

## 4. 调度器（MVP）

```
eligible nodes (status=online, capacity > used)
        │
        ▼
score = w1 * same_region
      + w2 * free_bw_ratio
      + w3 * online_rate
      - w4 * current_load
        │
        ▼
pick top-K → write assignments
```

> M2 引入更复杂画像（地理距离 + ISP + 历史成功率 + 成本）。

## 5. 数据流：完整一次任务分发

1. 运营端 → `POST /tasks`：传入 url、bytes、priority。
2. Scheduler 计算候选节点 → 写 `assignments`（状态 `assigned`）。
3. Node Agent → `POST /agent/pull`：拿到自己未完成的任务。
4. Node Agent → 拉源 / 缓存 / 服务 / 定期 `POST /agent/report`。
5. Scheduler 聚合 → `assignments.status` 推进。
6. 所有 assignment 完成 → `task.status = succeeded`。
7. Dashboard → `GET /stats/overview`：返回在线/任务/流量等聚合。

## 6. 持久化（MVP）

- **MVP**：内存 + BoltDB（嵌入式 KV），零依赖可演示。
- **M2**：Redis（状态）+ PostgreSQL（历史）+ Prometheus（指标）。
- **M3**：ClickHouse/ClickHouse-like 分析库（对账/报表）。

## 7. 部署

- **MVP**：单进程 `go run ./cmd/server` + 前端 `pnpm dev` + 一个内置 demo agent。
- **M2**：Docker Compose 起 redis / postgres / backend / frontend。
- **M3**：Kubernetes + Helm + 监控告警栈。

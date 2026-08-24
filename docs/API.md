# API 文档（v1）

## 通用约定

- Base URL: `http://<host>:8888`
- 鉴权: `X-PCDN-Token` header
  - 节点（agent）端: `agent-demo-token`
  - 运营（admin）端: `admin-demo-token`
- Content-Type: `application/json`
- 响应体格式: `{ "code": 0, "msg": "ok", "data": ... }`

## 节点（agent 端）

### POST /api/v1/nodes/register
节点首次接入，向控制面登记身份。

Request:
```json
{
  "name": "node-001",
  "region": "cn-east",
  "isp": "telecom",
  "tags": ["cache", "p2p"],
  "capacity_total_mb": 4096
}
```

Response data:
```json
{
  "id": "node_260824-XXXXXXXX",
  "name": "node-001",
  "region": "cn-east",
  "status": "online",
  "capacity_total_mb": 4096,
  "capacity_used_mb": 0,
  "created_at": "2026-...",
  "last_heartbeat_at": "2026-..."
}
```

### POST /api/v1/nodes/heartbeat
节点周期性心跳，附带资源使用与已分发字节增量。

Request:
```json
{
  "node_id": "node_260824-XXXXXXXX",
  "cpu_percent": 12.5,
  "mem_percent": 41.0,
  "up_bw_mbps": 22.5,
  "capacity_used_mb_delta": 0,
  "served_bytes_delta": 1024000
}
```

## 节点（admin 端）

### GET /api/v1/nodes
返回全部节点列表。

### GET /api/v1/nodes/:id
返回单个节点详情。

### DELETE /api/v1/nodes/:id
删除节点（MVP 同步删除）。

## 任务（admin 端）

### POST /api/v1/tasks
创建一个分发任务。

Request:
```json
{
  "url": "https://example.com/file.mp4",
  "bytes": 1048576,
  "priority": 5,
  "pref_region": "cn-east",
  "replicas": 2
}
```

### GET /api/v1/tasks
返回全部任务列表。

### GET /api/v1/tasks/:id
返回任务详情 + 全部 assignments。

## 任务（agent 端）

### POST /api/v1/agent/pull
节点拉取自己待执行的任务（自动转入 pulling 状态）。

Request:
```json
{
  "node_id": "node_260824-XXXXXXXX",
  "max": 5
}
```

Response data:
```json
[
  {
    "assignment_id": "asgn_260824-XXXXXXXX",
    "task_id": "task_260824-XXXXXXXX",
    "url": "https://example.com/file.mp4",
    "bytes": 1048576,
    "priority": 5
  }
]
```

### POST /api/v1/agent/report
节点回报任务进度或终态。

Request:
```json
{
  "assignment_id": "asgn_260824-XXXXXXXX",
  "node_id": "node_260824-XXXXXXXX",
  "status": "serving",
  "progress": 80,
  "reported_bytes": 838860
}
```

`status` 取值：`pulling` / `caching` / `serving` / `done` / `failed`。

## 统计

### GET /api/v1/stats/overview
Dashboard 概览：
```json
{
  "online_nodes": 3,
  "total_nodes": 5,
  "active_tasks": 2,
  "total_tasks": 10,
  "served_bytes_total": 104857600,
  "up_bw_avg_mbps": 18.5,
  "generated_at": "2026-..."
}
```

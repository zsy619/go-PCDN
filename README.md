# go-PCDN · 边缘计算知识库（PCDN 调度平台）

> 一个面向 **个人/小型机房/边缘节点** 的可编程 CDN（PCDN）调度与运营平台。
> 基于 **Go + Hertz** 后端、**Vue3 + Vite + TypeScript** 前端，目标是用一套最小可用闭环（MVP）打通"节点接入 → 任务调度 → 数据回报 → 运营管理"的链路，再逐步叠加智能化和商业化能力。

---

## 0. 30 秒摘要

| 维度 | MVP（M1） | 智能化（M2） | 商业化（M3） |
| --- | --- | --- | --- |
| 核心能力 | 节点注册/心跳、任务下发/回报、基础统计 | 节点画像、动态打分、智能选路、限速/拥塞控制 | 计费/结算、套餐/工单、多租户隔离、SLA 看板 |
| 调度闭环 | ✅ **优先验证** | 强化决策质量 | 强化商业决策 |
| 用户角色 | 平台运营 | 平台运营 + 算法 | 平台运营 + 客户 + 节点主 |
| 部署形态 | 单进程 + SQLite/内存 | 集群（Redis + 多实例） | 集群 + 监控告警 + 自动化运营 |

> 立项原则：**先跑通闭环，再追求完美**。M1 必须可演示、可复现、可压测。

---

## 1. 仓库结构

```
go-PCDN/
├── backend/                 Go + Hertz 后端（调度中心 + API）
│   ├── cmd/server/          控制面入口
│   ├── cmd/agent/           参考实现：边缘节点 agent（可执行任务）
│   ├── internal/
│   │   ├── config/          配置加载
│   │   ├── router/          Hertz 路由注册
│   │   ├── handler/         HTTP handler（RESTful）
│   │   ├── middleware/      鉴权、日志、限流、CORS
│   │   ├── model/           领域模型
│   │   ├── service/         业务服务
│   │   ├── scheduler/       任务调度核心（节点打分 / 选路）
│   │   ├── store/           持久化（MVP: 内存 + BoltDB/SQLite）
│   │   └── pkg/             工具（日志、响应、ID 生成）
│   ├── conf/                配置文件
│   └── scripts/             启动 / 压测 / 数据填充脚本
├── frontend/                Vue3 + Vite + TS 后台
│   ├── src/views/           业务页面（Dashboard/Nodes/Tasks/Settings）
│   ├── src/api/             后端 API 封装
│   ├── src/stores/          Pinia 状态管理
│   └── src/components/      通用组件
├── knowledge/               边缘计算 / PCDN 知识库（持续完善）
├── deploy/docker/           Docker / Compose 编排
├── docs/                    架构图、API 文档、变更日志
└── README.md
```

---

## 2. 界面预览

> 实景截图来自：Hertz 后端 + Vite 前端 + 内置 demo 数据（5 节点 / 200 任务 / 3 租户）。

| 页面 | 截图 |
| --- | --- |
| Dashboard · 总览 | ![Dashboard](./docs/screenshots/dashboard.png) |
| 节点管理 · Nodes | ![Nodes](./docs/screenshots/nodes.png) |
| 任务调度 · Tasks | ![Tasks](./docs/screenshots/tasks.png) |
| 调度智能 · Scheduling（M2） | ![Scheduling](./docs/screenshots/scheduling.png) |
| 商业计费 · Billing（M3） | ![Billing](./docs/screenshots/billing.png) |
| 3D 边缘演示 · Three.js | ![Demo3D](./docs/screenshots/demo3d.png) |

---

## 3. 一键搭建

> 前提：本地已安装 **Go ≥ 1.22**、**Node ≥ 20**、**pnpm ≥ 9**。

```bash
# 克隆/进入项目
cd go-PCDN

# 后端
cd backend
go mod tidy
go run ./cmd/server        # 默认监听 :8888

# 前端（新终端）
cd ../frontend
pnpm install
pnpm dev                   # 默认 http://localhost:5173

# 一键启动两个服务（顶层）
cd ..
./scripts/dev.sh           # mac/linux
```

更多细节参见 [docs/QUICKSTART.md](docs/QUICKSTART.md)。

---

## 4. MVP 调度闭环

```
+----------+      注册/心跳      +-----------------+
|  Edge    |  ────────────────▶  |  Control Plane  |
|  Node    |                     |  (Hertz 后端)   |
|  Agent   |  ◀── 任务下发 ──    |                 |
|          |  ─── 任务回报 ──▶   |  Scheduler      |
+----------+                     +-----------------+
```

**最小闭环（M1）**：

1. **节点注册**：节点提交 `node_id`、`region`、`tags`、公网/内网可达信息。
2. **心跳维持**：节点每 N 秒上报 `cpu/mem/disk/上行带宽`，调度器维护节点健康状态。
3. **任务下发**：运营端创建一个"内容分发任务"（拉取某资源 → 缓存 → 服务用户），调度器按"在线 + 同地域 + 资源余量"打分选节点。
4. **结果回报**：节点定期回报"已分发字节数 / 命中次数 / 上行流量"，调度器聚合统计。
5. **可视化**：前端 Dashboard 看实时在线节点、任务进行中状态、分发总量。

**完成定义（DoD）**：

- 启动后端 + 前端 + 一个内置 demo agent，5 分钟内可看到 Dashboard 数据跳动。
- 提供 Postman/HTTP 脚本可手动触发"注册 → 下发 → 回报 → 统计"全链路。
- 提供 README + 架构图 + 演进路线。

---

## 5. 演进路线

### M1 — MVP（当前）
- 控制面 API、内存 + BoltDB 持久化、最小调度器、Dashboard
- demo agent（模拟节点）

### M2 — 智能化
- 节点画像：地理、ISP、出口带宽、稳定性（在线率/抖动/失败率）
- 动态打分：成本、延迟、命中率加权
- 拥塞控制：令牌桶 / 自适应限速
- 监控告警：Prometheus metrics、告警规则

### M3 — 商业化
- 多租户、套餐/计费/结算、工单系统
- SLA 看板、客户自助接入、对账与发票
- 收入分析、运营活动（节点激励、流量补贴）

---

## 6. 知识库

边缘计算 / PCDN 的领域知识沉淀在 `knowledge/` 目录：

- `knowledge/pcdn-overview.md` — 行业概述与技术原理
- `knowledge/architecture.md` — 系统架构与术语表
- `knowledge/scheduling.md` — 调度策略综述
- `knowledge/edge-computing.md` — 边缘计算概念地图
- `knowledge/references.md` — 参考资料与待联网补充的链接

知识库处于持续完善中，欢迎补充。

---

## 7. 贡献与许可

本仓库为个人/团队学习与项目原型，按 MIT 协议开源。

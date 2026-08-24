# Changelog

## v0.1.0 (M1) - MVP

### 后端 (Go + Hertz)
- 控制面 API（节点、任务、统计）
- 内存版 store（MVP）
- 调度器 MVP：基于在线状态 + 容量 + 在线率的简单打分
- Demo Agent：注册 + 心跳 + 拉任务 + 模拟执行 + 回报
- Hertz 路由 + 中间件（Recovery / Logger / Auth / CORS）

### 前端 (Vue3 + Vite + TS)
- Element Plus 后台布局
- Dashboard（在线节点 / 活跃任务 / 总流量 / 平均带宽）
- 节点管理（列表 / 注册 / 删除）
- 任务调度（创建 / 列表 / 详情含分配）
- 系统设置（健康检查 / 概览 / 演进说明）
- Vite 代理到后端 :8888

### 工具与文档
- 一键启动脚本 `scripts/dev.sh` + `scripts/stop.sh`
- 后端 Makefile
- Docker Compose（M2 阶段使用）
- Dockerfile 多阶段构建
- 顶层 README + 后端 README + 前端 README
- 知识库（PCDN/Edge/Architecture/Scheduling/References）
- docs: QUICKSTART / API / ARCHITECTURE / ROADMAP

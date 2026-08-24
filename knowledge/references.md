# 参考资料 & 待联网补充

## 1. 已收录
- 本仓库内的 `pcdn-overview.md`, `architecture.md`, `scheduling.md`, `edge-computing.md`
- 项目代码注释（持续完善）

## 2. 待联网补充（环境受限时由人工补充）

> 本知识库当前在受限环境下生成，**联网搜索因余额受限失败**。建议人工或后续联网补全以下条目：

### 行业资料
- [ ] **PCDN 行业现状报告**：阿里云、网宿、火山引擎公开白皮书
- [ ] **运营商 PCDN 合规政策**：家庭带宽上行合规边界
- [ ] **CDN 调度故障复盘**：行业大型故障的根因分析

### 技术资料
- [ ] **Consistent Hashing** 原始论文与改进（Bounded-load Consistent Hashing 等）
- [ ] **边缘计算白皮书**：Linux Foundation Edge、CNCF Edge
- [ ] **QUIC/HTTP3 在 PCDN 中的实践**
- [ ] **强化学习在 CDN 调度中的应用**（RL-CDN 相关论文）

### 工具与框架
- [ ] Cloudflare Workers 架构
- [ ] Livepeer / Theta 网络节点运营
- [ ] Prometheus / Grafana 在 CDN 中的实践

### 项目内部
- [ ] 我们的 demo agent 数据收集 → 节点画像
- [ ] 调度策略 A/B 实验设计

## 3. 建议补充方式

1. 在能联网的环境下补充
2. 抓取网页 → 转 markdown → 摘录到对应文件
3. 论文 → 提炼核心思路 → 写入 `scheduling.md`
4. 行业事件 → 写入 `docs/incidents.md`（如有）

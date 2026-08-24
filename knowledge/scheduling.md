# 调度策略综述

## 1. 调度目标

PCDN 调度器的目标函数：

```
max  Σ   ( 命中收益 × 节点贡献 )
node
s.t.   capacity(node) ≥ used(node) + delta
       node.status == online
       task.reachability ⊆ node.tags
```

## 2. 经典策略

### 2.1 一致性哈希
- **原理**：把 url hash 到环上，每个 node 负责一段区间。
- **优点**：增减节点只影响邻居；天然稳定。
- **缺点**：不考虑地理和容量。

### 2.2 加权轮询 / 加权最小连接
- **原理**：按权重分配或选择连接数最少的节点。
- **优点**：简单、稳定。
- **缺点**：不考虑节点能力差异。

### 2.3 Geo-aware 调度
- **原理**：先按 region/ISP 圈选，再按资源余量排序。
- **优点**：延迟可控。
- **缺点**：region 维度划分过粗。

### 2.4 动态打分（本项目 M2 采用）
- **原理**：score = Σ wᵢ × featureᵢ
- 特征：同地域、出口带宽、在线率、历史成功率、当前负载、节点成本。
- **优点**：灵活、可解释。
- **缺点**：权重需调优，需要反馈数据。

### 2.5 学习式调度
- **原理**：用强化学习 / Bandit 探索最优分配。
- **优点**：在线自适应。
- **缺点**：冷启动难、可解释性差。

## 3. 调度闭环的关键设计

- **可观测**：调度决策必须留痕，便于复盘与回灌学习。
- **可回滚**：调度策略变更需支持回退。
- **公平性**：避免单个任务独占热门节点。
- **幂等**：同一任务被重复调度不应产生副作用。
- **冷启动**：M1 阶段需有"默认策略"，确保零数据时也能工作。

## 4. 反作弊与风控

- 节点伪造上报：交叉验证（心跳 + 实际下载量）。
- 节点抢单：限速 + 配额。
- 客户刷量：流量上限 + 异常检测。

## 5. MVP 调度策略

```go
// 伪代码
func Pick(task Task, nodes []Node) []Node {
    var eligible []Node
    for _, n := range nodes {
        if n.Status == "online" && n.Capacity.Free > task.Bytes {
            eligible = append(eligible, n)
        }
    }
    sort.Slice(eligible, func(i, j int) bool {
        return score(eligible[i], task) > score(eligible[j], task)
    })
    return eligible[:min(K, len(eligible))]
}

func score(n Node, t Task) float64 {
    sameRegion := boolToFloat(n.Region == t.PrefRegion)
    freeRatio := float64(n.Capacity.Free) / float64(n.Capacity.Total)
    onlineRate := n.Stats.OnlineRate
    load := float64(n.Used) / float64(n.Capacity.Total)
    return 1.0*sameRegion + 2.0*freeRatio + 1.0*onlineRate - 1.5*load
}
```

## 6. M2/M3 演进

- 引入**节点画像持久化**：在线率、平均延迟、抖动。
- 引入**特征工程 + 简单回归 / GBDT 模型**辅助打分。
- 引入**强化学习**做长程收益优化。
- 引入**多租户隔离**：每个租户独立调度视图。

## 7. 待联网补充

- 主流 CDN 厂商的调度策略细节（公开资料有限）。
- 学术界相关论文（如 Consistent Hashing、Bounded-load Consistent Hashing）。
- 行业事件（如某 CDN 调度故障复盘）。

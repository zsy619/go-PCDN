import axios from 'axios'
import type { Metrics } from '@/types/agent'

// 5 个测试节点，每个监听 9001-9005；通过 vite proxy 转发
// 浏览器 → :5173/agent-9001/metrics → :9001/metrics
const AGENT_PORTS = [9001, 9002, 9003, 9004, 9005]

export const AgentsApi = {
  /** 拉取单个 agent 的 metrics */
  metrics: (port: number) =>
    axios.get<Metrics>(`/agent-${port}/metrics`, { timeout: 4000 }).then(r => r.data),

  /** 并发拉取所有 5 个 agent 的 metrics（失败容错） */
  all: async (): Promise<Metrics[]> => {
    const results = await Promise.allSettled(
      AGENT_PORTS.map(p =>
        axios.get<Metrics>(`/agent-${p}/metrics`, { timeout: 4000 }).then(r => r.data)
      )
    )
    return results
      .filter((r): r is PromiseFulfilledResult<Metrics> => r.status === 'fulfilled')
      .map(r => r.value)
  }
}

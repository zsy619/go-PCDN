import axios from 'axios'

// 单个节点的评分分项
export interface ScoreBreakdown {
  node_id: string
  node_name: string
  region: string
  same_region_hit: boolean
  same_region: number
  free_ratio: number
  free_ratio_score: number
  online_rate: number
  online_rate_score: number
  active_tasks: number
  load_score: number
  bandwidth_mbps: number
  bandwidth_score: number
  total: number
}

export interface DecisionLog {
  at: string
  task_id: string
  url: string
  pref_region: string
  picks: ScoreBreakdown[]
  skipped: ScoreBreakdown[]
}

export const DecisionsApi = {
  recent: () =>
    axios.get<{ code: number; data: DecisionLog[] }>('/api/v1/stats/decisions')
      .then(r => r.data.data || []),
}

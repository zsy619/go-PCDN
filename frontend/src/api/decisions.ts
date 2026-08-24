import axios from 'axios'

// 单个节点的评分分项
interface ScoreEntryBase {
  node_id: string
  node_name: string
  region: string
  score?: number
  total?: number
  picked: boolean
  reason: string
  online_rate?: number
  free_ratio?: number
  up_bandwidth?: number
}

export interface DecisionLog {
  at?: string
  id?: number
  task_id: string
  url: string
  pref_region: string
  picks: ScoreEntryBase[]
  skipped: ScoreEntryBase[]
}

export interface DecisionRow {
  id: number
  task_id: string
  tenant_id: string
  url: string
  pref_region: string
  replicas_need: number
  candidates: number
  picked_count: number
  top_score: number
  avg_score: number
  score_spread: number
  duration_ms: number
  result: string
  created_at: string
  picks: ScoreEntryBase[]
  skipped: ScoreEntryBase[]
  pick_node_ids: string[]
  skip_reasons: Record<string, number>
}

export interface TimelinePoint {
  bucket: string
  total: number
  succeeded: number
  avg_top_score: number
  avg_candidates: number
  avg_picked: number
  by_region: Record<string, number>
  success_rate: number
  updated_at: string
}

export interface ReasonCount {
  reason: string
  count: number
}

const token = { 'X-PCDN-Token': 'admin-demo-token' }

const get = <T>(url: string, params?: Record<string, any>) =>
  axios.get<{ code: number; data: T }>('/api/v1' + url, { headers: token, params }).then(r => r.data.data)

const post = <T>(url: string, body?: any) =>
  axios.post<{ code: number; data: T }>('/api/v1' + url, body, { headers: token }).then(r => r.data.data)

export const DecisionsApi = {
  recent: () =>
    axios.get<{ code: number; data: DecisionLog[] }>('/api/v1/stats/decisions', { headers: token })
      .then(r => r.data.data || []),
  list: (params?: { limit?: number; offset?: number; region?: string; task_id?: string; tenant_id?: string }) =>
    get<{ list: DecisionRow[]; total: number; limit: number; offset: number }>('/decisions', params),
  detail: (id: number) => get<DecisionRow>('/decisions/' + id),
  stats: () => get<any>('/decisions/stats'),
  timeline: (hours = 24) => get<{ from: string; to: string; hours: number; points: TimelinePoint[] }>('/decisions/timeline', { hours }),
  reasons: (hours = 24, limit = 10) => get<{ since: string; hours: number; reasons: ReasonCount[] }>('/decisions/reasons', { hours, limit }),
  byNode: () => get<Record<string, number>>('/decisions/by-node'),
  nodeHistory: (nodeId: string, limit = 20) => get<{ node_id: string; list: DecisionRow[]; count: number }>('/decisions/node/' + nodeId, { limit }),
  seed: (count = 200, hours = 48) => post<{ created: number; hours: number }>('/admin/seed-decisions?count=' + count + '&hours=' + hours, {}),
}

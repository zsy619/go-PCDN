export interface Task {
  id: string
  url: string
  bytes: number
  priority: number
  pref_region: string
  replicas: number
  status: 'pending' | 'dispatching' | 'running' | 'succeeded' | 'failed' | 'canceled'
  total_assigned: number
  total_succeeded: number
  total_failed: number
  created_at: string
  updated_at: string
  finished_at?: string
}

export interface Assignment {
  id: string
  task_id: string
  node_id: string
  status: 'assigned' | 'pulling' | 'caching' | 'serving' | 'done' | 'failed'
  progress: number
  reported_bytes: number
  error?: string
  created_at: string
  updated_at: string
}

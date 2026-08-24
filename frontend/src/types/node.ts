export interface Node {
  id: string
  name: string
  region: string
  isp: string
  tags: string[]
  status: 'pending' | 'online' | 'busy' | 'offline' | 'banned'
  capacity_total_mb: number
  capacity_used_mb: number
  cpu_percent: number
  mem_percent: number
  up_bw_mbps: number
  online_rate: number
  served_bytes: number
  heartbeat_count: number
  created_at: string
  last_heartbeat_at: string
}

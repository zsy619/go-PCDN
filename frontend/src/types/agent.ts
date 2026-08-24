export interface Metrics {
  node_id: string
  name: string
  region: string
  isp: string
  listen: string
  lat: number
  lng: number
  cpu_percent: number
  mem_percent: number
  up_bw_mbps: number
  served_bytes: number
  heartbeat_count: number
  active_tasks: number
  last_update: string
}

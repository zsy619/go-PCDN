// 健康度评估模块（多维度加权）

export interface HealthDims {
  cpu: number        // 0-100 (越大越好)
  mem: number        // 0-100
  load: number       // 0-100 (任务负载越低越好)
  bandwidth: number  // 0-100
  onlineRate: number // 0-100
  heartbeat: number  // 0-100 (心跳新鲜度)
  capacity: number   // 0-100 (剩余容量)
}

export interface HealthResult {
  score: number        // 综合 0-100
  level: 'excellent' | 'good' | 'fair' | 'poor' | 'critical' | 'offline'
  levelLabel: string
  levelColor: string
  dims: HealthDims
  reasons: string[]    // 扣分项说明
  online: boolean
}

export function evalHealth(node: any, maxActiveTasks: number = 30): HealthResult {
  const online = node.status === 'online'
  if (!online) {
    return {
      score: 0,
      level: 'offline',
      levelLabel: '⚫ 离线',
      levelColor: '#94a3b8',
      dims: { cpu: 0, mem: 0, load: 0, bandwidth: 0, onlineRate: 0, heartbeat: 0, capacity: 0 },
      reasons: ['节点离线/异常'],
      online: false,
    }
  }

  // 单维度归一化（越大越健康，0-100）
  const cpu = clamp(100 - (node.cpu_percent || 0), 0, 100)
  const mem = clamp(100 - (node.mem_percent || 0), 0, 100)
  const load = clamp(100 - ((node.active_tasks || 0) / maxActiveTasks) * 100, 0, 100)
  const bandwidth = clamp(((node.up_bw_mbps || 0) / 100) * 100, 0, 100)
  const onlineRate = clamp((node.online_rate || 0) * 100, 0, 100)
  const heartbeat = heartbeatFresh(node.last_heartbeat_at)
  const capTotal = node.capacity_total_mb || 0
  const capacity = capTotal > 0
    ? clamp(100 - ((node.capacity_used_mb || 0) / capTotal) * 100, 0, 100)
    : 100

  // 加权打分
  const score = Math.round(
    cpu * 0.18 +
    mem * 0.15 +
    load * 0.18 +
    bandwidth * 0.12 +
    onlineRate * 0.12 +
    heartbeat * 0.15 +
    capacity * 0.10
  )

  // 扣分项
  const reasons: string[] = []
  if (cpu < 60) reasons.push('CPU 偏高 (' + (node.cpu_percent || 0).toFixed(0) + '%)')
  if (mem < 60) reasons.push('内存偏高 (' + (node.mem_percent || 0).toFixed(0) + '%)')
  if (load < 50) reasons.push('任务负载高 (' + (node.active_tasks || 0) + ' 任务)')
  if (bandwidth < 30) reasons.push('上行带宽不足 (' + (node.up_bw_mbps || 0).toFixed(1) + ' Mbps)')
  if (onlineRate < 80) reasons.push('在线率偏低 (' + (node.online_rate || 0).toFixed(2) + ')')
  if (heartbeat < 60) reasons.push('心跳延迟 (' + heartbeatFreshSeconds(node.last_heartbeat_at) + 's 前)')
  if (capacity < 20) reasons.push('剩余容量不足 (' + capacity.toFixed(0) + '%)')

  let level: HealthResult['level']
  let levelLabel: string
  let levelColor: string
  if (score >= 90) { level = 'excellent'; levelLabel = '🟢 优秀'; levelColor = '#10b981' }
  else if (score >= 75) { level = 'good'; levelLabel = '🔵 良好'; levelColor = '#3b82f6' }
  else if (score >= 60) { level = 'fair'; levelLabel = '🟡 一般'; levelColor = '#f59e0b' }
  else if (score >= 40) { level = 'poor'; levelLabel = '🟠 较差'; levelColor = '#fb923c' }
  else { level = 'critical'; levelLabel = '🔴 告警'; levelColor = '#ef4444' }

  return {
    score,
    level,
    levelLabel,
    levelColor,
    dims: { cpu, mem, load, bandwidth, onlineRate, heartbeat, capacity },
    reasons,
    online: true,
  }
}

function heartbeatFresh(ts: string | Date): number {
  if (!ts) return 0
  const last = typeof ts === 'string' ? new Date(ts).getTime() : ts.getTime()
  const agoSec = (Date.now() - last) / 1000
  // 0s=100, 30s=0 (线性衰减)
  return clamp(100 - (agoSec / 30) * 100, 0, 100)
}

function heartbeatFreshSeconds(ts: string | Date): number {
  if (!ts) return 999
  const last = typeof ts === 'string' ? new Date(ts).getTime() : ts.getTime()
  return Math.round((Date.now() - last) / 1000)
}

function clamp(v: number, lo: number, hi: number): number {
  return Math.max(lo, Math.min(hi, v))
}

// 用于浮层显示
export const DIM_LABELS: Record<keyof HealthDims, string> = {
  cpu: 'CPU 空闲',
  mem: '内存空闲',
  load: '负载空闲',
  bandwidth: '上行带宽',
  onlineRate: '在线率',
  heartbeat: '心跳新鲜',
  capacity: '剩余容量',
}

export const DIM_WEIGHTS: Record<keyof HealthDims, number> = {
  cpu: 0.18,
  mem: 0.15,
  load: 0.18,
  bandwidth: 0.12,
  onlineRate: 0.12,
  heartbeat: 0.15,
  capacity: 0.10,
}


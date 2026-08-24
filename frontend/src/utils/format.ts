export function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`
  const units = ['KB', 'MB', 'GB', 'TB', 'PB']
  let i = -1
  let v = n
  do {
    v /= 1024
    i++
  } while (v >= 1024 && i < units.length - 1)
  return `${v.toFixed(2)} ${units[i]}`
}

export function formatTime(iso?: string): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (isNaN(d.getTime())) return iso
  return d.toLocaleString()
}

export function formatPercent(v: number, digits = 1): string {
  return `${(v * 100).toFixed(digits)}%`
}

export function statusColor(status: string): string {
  switch (status) {
    case 'online':
    case 'succeeded':
    case 'done':
    case 'serving':
      return 'success'
    case 'pending':
    case 'dispatching':
    case 'assigned':
    case 'pulling':
    case 'caching':
    case 'running':
      return 'warning'
    case 'failed':
    case 'offline':
    case 'banned':
      return 'danger'
    default:
      return 'info'
  }
}

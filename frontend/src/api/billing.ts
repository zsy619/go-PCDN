import { http } from './http'

export interface Tenant {
  id: string
  name: string
  region: string
  plan: string
  monthly_fee: number
  per_gb_price: number
  per_mbps_day: number
  contact?: string
  active: boolean
  notes?: string
  created_at: string
}

export interface UsageStats {
  tenant_id: string
  tenant_name: string
  region: string
  plan: string
  served_bytes: number
  served_gb: number
  tasks_total: number
  tasks_succeeded: number
  tasks_failed: number
  success_rate: number
  avg_bandwidth_mbps: number
  active: boolean
}

export interface DailyUsage {
  id: number
  tenant_id: string
  date: string
  served_bytes: number
  served_gb: number
  tasks_total: number
  tasks_succeeded: number
  bandwidth_mbps: number
}

export interface BillLineItem {
  kind: string
  description: string
  quantity: number
  unit_price: number
  amount: number
}

export interface Bill {
  tenant_id: string
  tenant_name: string
  period: string
  status: string
  items: BillLineItem[]
  monthly_fee: number
  traffic_gb: number
  traffic_fee: number
  p95_mbps: number
  bandwidth_fee: number
  days_in_month: number
  tasks_total: number
  tasks_succeeded: number
  success_rate: number
  sla: number
  subtotal: number
  discount_rate: number
  discount: number
  total: number
  notes?: string
  generated_at: string
  paid_at?: string | null
}

export const BillingApi = {
  tenants: () => http.get<Tenant[]>('/billing/tenants') as unknown as Promise<Tenant[]>,
  tenant: (id: string) => http.get<Tenant>('/billing/tenant/' + id) as unknown as Promise<Tenant>,
  upsertTenant: (t: Partial<Tenant>) => http.post<Tenant>('/billing/tenant', t) as unknown as Promise<Tenant>,
  usage: () => http.get<UsageStats[]>('/billing/usage') as unknown as Promise<UsageStats[]>,
  daily: (tenantId: string, days = 30) => http.get<DailyUsage[]>('/billing/daily', { params: { tenant_id: tenantId, days } }) as unknown as Promise<DailyUsage[]>,
  bills: (params?: { tenant_id?: string; period?: string }) => http.get<{ list: Bill[]; total: number }>('/billing/bills', { params }) as unknown as Promise<{ list: Bill[]; total: number }>,
  bill: (tenantId: string, period?: string) => http.get<Bill>('/billing/bill/' + tenantId, { params: period ? { period } : {} }) as unknown as Promise<Bill>,
  history: (tenantId: string, period: string) => http.get<Bill>('/billing/history/' + tenantId, { params: { period } }) as unknown as Promise<Bill>,
  tenantHistory: (tenantId: string, months = 6) => http.get<Bill[]>('/billing/tenant-history/' + tenantId, { params: { months } }) as unknown as Promise<Bill[]>,
  generate: (tenantId: string, period?: string) => http.post<Bill>('/billing/generate', null, { params: { tenant_id: tenantId, period } }) as unknown as Promise<Bill>,
  generateAll: (period?: string) => http.post<{ period: string; bills: Bill[]; count: number }>('/billing/generate-all', null, { params: period ? { period } : {} }) as unknown as Promise<{ period: string; bills: Bill[]; count: number }>,
  markPaid: (tenantId: string, period: string) => http.post('/billing/mark-paid', null, { params: { tenant_id: tenantId, period } }),
  seed: (dailyDays = 30) => http.post('/admin/seed-billing', { daily_days: dailyDays }),
}

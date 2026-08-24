import axios from 'axios'

export interface Tenant {
  id: string
  name: string
  region: string
  plan: string
  monthly_fee: number
  per_gb_price: number
  per_mbps_day: number
}

export interface UsageStats {
  tenant_id: string
  tenant_name: string
  region: string
  served_bytes: number
  served_gb: number
  tasks_total: number
  tasks_succeeded: number
  success_rate: number
  avg_bandwidth_mbps: number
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
  items: BillLineItem[]
  subtotal: number
  discount: number
  total: number
  generated_at: string
}

export const BillingApi = {
  tenants: () => axios.get('/api/v1/billing/tenants').then(r => (r.data.data || []) as Tenant[]),
  usage: () => axios.get('/api/v1/billing/usage').then(r => (r.data.data || []) as UsageStats[]),
  bills: (period?: string) => axios.get('/api/v1/billing/bills', { params: period ? { period } : {} }).then(r => (r.data.data || []) as Bill[]),
  bill: (tenantId: string, period?: string) => axios.get('/api/v1/billing/bill/' + tenantId, { params: period ? { period } : {} }).then(r => r.data.data as Bill),
}


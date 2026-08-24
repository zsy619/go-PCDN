import { http } from './http'
import type { Node } from '@/types/node'

export const NodesApi = {
  list: () => http.get<Node[]>('/nodes').then((d: any) => (Array.isArray(d) ? d : (d?.data || []))),
  get: (id: string) => http.get<Node>(`/nodes/${id}`),
  remove: (id: string) => http.delete(`/nodes/${id}`),
  register: (payload: { name: string; region: string; isp: string; capacity_total_mb: number; tags?: string[] }) =>
    http.post<Node>('/nodes/register', payload)
}

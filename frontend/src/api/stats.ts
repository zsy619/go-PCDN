import { http } from './http'
import type { OverviewStats } from '@/types/stats'

export const StatsApi = {
  overview: () => http.get<OverviewStats>('/stats/overview')
}

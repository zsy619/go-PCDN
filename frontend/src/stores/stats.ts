import { defineStore } from 'pinia'
import { ref } from 'vue'
import { StatsApi } from '@/api/stats'
import type { OverviewStats } from '@/types/stats'

export const useStatsStore = defineStore('stats', () => {
  const overview = ref<OverviewStats | null>(null)
  const loading = ref(false)

  async function refresh() {
    loading.value = true
    try {
      overview.value = await StatsApi.overview()
    } finally {
      loading.value = false
    }
  }

  return { overview, loading, refresh }
})

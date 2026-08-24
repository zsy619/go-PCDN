import { defineStore } from 'pinia'
import { ref } from 'vue'
import { NodesApi } from '@/api/nodes'
import type { Node } from '@/types/node'

export const useNodesStore = defineStore('nodes', () => {
  const nodes = ref<Node[]>([])
  const loading = ref(false)

  async function refresh() {
    loading.value = true
    try {
      nodes.value = await NodesApi.list()
    } finally {
      loading.value = false
    }
  }

  async function registerNode(payload: { name: string; region: string; isp: string; capacity_total_mb: number; tags?: string[] }) {
    const n = await NodesApi.register(payload)
    await refresh()
    return n
  }

  async function removeNode(id: string) {
    await NodesApi.remove(id)
    await refresh()
  }

  return { nodes, loading, refresh, registerNode, removeNode }
})

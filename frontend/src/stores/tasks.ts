import { defineStore } from 'pinia'
import { ref } from 'vue'
import { TasksApi } from '@/api/tasks'
import type { Task } from '@/types/task'

export const useTasksStore = defineStore('tasks', () => {
  const tasks = ref<Task[]>([])
  const loading = ref(false)

  async function refresh() {
    loading.value = true
    try {
      tasks.value = await TasksApi.list()
    } finally {
      loading.value = false
    }
  }

  async function create(payload: { url: string; bytes: number; priority: number; pref_region: string; replicas: number }) {
    const t = await TasksApi.create(payload)
    await refresh()
    return t
  }

  return { tasks, loading, refresh, create }
})

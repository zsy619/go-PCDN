import { http } from './http'
import type { Task, Assignment } from '@/types/task'

export const TasksApi = {
  list: () => http.get<Task[]>('/tasks'),
  get: (id: string) => http.get<{ task: Task; assignments: Assignment[] }>(`/tasks/${id}`),
  create: (payload: { url: string; bytes: number; priority: number; pref_region: string; replicas: number }) =>
    http.post<Task>('/tasks', payload)
}

import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

const Layout = () => import('@/layouts/MainLayout.vue')

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    component: Layout,
    children: [
      { path: '', redirect: '/dashboard' },
      { path: 'dashboard', name: 'dashboard', component: () => import('@/views/dashboard/Index.vue'), meta: { title: 'Dashboard' } },
      { path: 'nodes', name: 'nodes', component: () => import('@/views/nodes/Index.vue'), meta: { title: '节点管理' } },
      { path: 'tasks', name: 'tasks', component: () => import('@/views/tasks/Index.vue'), meta: { title: '任务调度' } },
      { path: 'demo3d', name: 'demo3d', component: () => import('@/views/Demo3D.vue'), meta: { title: '3D 边缘演示' } },
      { path: 'scheduling', name: 'scheduling', component: () => import('@/views/Scheduling.vue'), meta: { title: '调度智能' } },
      { path: 'billing', name: 'billing', component: () => import('@/views/Billing.vue'), meta: { title: '商业计费' } },
      { path: 'settings', name: 'settings', component: () => import('@/views/settings/Index.vue'), meta: { title: '系统设置' } }
    ]
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/dashboard'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.afterEach((to) => {
  const t = (to.meta?.title as string) || 'PCDN'
  document.title = `${t} · PCDN 控制台`
})

export default router

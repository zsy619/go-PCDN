<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref, computed } from 'vue'
import { useStatsStore } from '@/stores/stats'
import { useNodesStore } from '@/stores/nodes'
import { useTasksStore } from '@/stores/tasks'
import { formatBytes, formatPercent, formatTime, statusColor } from '@/utils/format'

const stats = useStatsStore()
const nodesStore = useNodesStore()
const tasksStore = useTasksStore()

const onlineRate = computed(() => {
  if (!stats.overview || stats.overview.total_nodes === 0) return 0
  return stats.overview.online_nodes / stats.overview.total_nodes
})

let timer: number | undefined
onMounted(async () => {
  await Promise.all([stats.refresh(), nodesStore.refresh(), tasksStore.refresh()])
  timer = window.setInterval(async () => {
    await Promise.all([stats.refresh(), nodesStore.refresh(), tasksStore.refresh()])
  }, 5000)
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})

const recentNodes = computed(() => nodesStore.nodes.slice(0, 5))
const activeTasks = computed(() => tasksStore.tasks.filter(t => ['pending', 'dispatching', 'running'].includes(t.status)))
</script>

<template>
  <div class="dashboard">
    <el-row :gutter="16">
      <el-col :span="6">
        <el-card class="metric">
          <div class="muted">在线节点</div>
          <div class="value">{{ stats.overview?.online_nodes ?? '-' }} / {{ stats.overview?.total_nodes ?? '-' }}</div>
          <div class="muted">{{ formatPercent(onlineRate) }} 在线率</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="metric">
          <div class="muted">活跃任务</div>
          <div class="value">{{ stats.overview?.active_tasks ?? '-' }}</div>
          <div class="muted">共 {{ stats.overview?.total_tasks ?? '-' }} 个</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="metric">
          <div class="muted">总分发流量</div>
          <div class="value">{{ formatBytes(stats.overview?.served_bytes_total ?? 0) }}</div>
          <div class="muted">边缘节点累计</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="metric">
          <div class="muted">平均上行带宽</div>
          <div class="value">{{ (stats.overview?.up_bw_avg_mbps ?? 0).toFixed(1) }} Mbps</div>
          <div class="muted">实时均值</div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16" class="mt">
      <el-col :span="12">
        <el-card>
          <template #header><strong>最近接入节点</strong></template>
          <el-table :data="recentNodes" stripe size="small">
            <el-table-column prop="id" label="ID" width="170" />
            <el-table-column prop="name" label="名称" width="120" />
            <el-table-column prop="region" label="地域" width="100" />
            <el-table-column label="状态" width="90">
              <template #default="{ row }">
                <el-tag :type="statusColor(row.status) as any" size="small">{{ row.status }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="心跳时间" >
              <template #default="{ row }">{{ formatTime(row.last_heartbeat_at) }}</template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card>
          <template #header><strong>活跃任务</strong></template>
          <el-table :data="activeTasks" stripe size="small">
            <el-table-column prop="id" label="ID" width="170" />
            <el-table-column prop="url" label="URL" show-overflow-tooltip />
            <el-table-column label="状态" width="110">
              <template #default="{ row }">
                <el-tag :type="statusColor(row.status) as any" size="small">{{ row.status }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="进度" width="120">
              <template #default="{ row }">
                {{ row.total_succeeded }} / {{ row.replicas }}
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>

    <el-card class="mt">
      <template #header>
        <strong>调度闭环说明</strong>
      </template>
      <ol class="explain">
        <li>边缘节点通过 <code>POST /api/v1/nodes/register</code> 注册。</li>
        <li>节点周期性 <code>POST /api/v1/nodes/heartbeat</code> 上报资源。</li>
        <li>运营端 <code>POST /api/v1/tasks</code> 创建分发任务。</li>
        <li>调度器按在线 + 容量 + 在线率打分 → 写 assignments。</li>
        <li>节点 <code>POST /api/v1/agent/pull</code> 拉任务 → 执行 → <code>POST /api/v1/agent/report</code> 回报。</li>
        <li>Dashboard 汇总后实时展示。</li>
      </ol>
    </el-card>
  </div>
</template>

<style scoped>
.dashboard > * + * { margin-top: 16px; }
.metric .value { font-size: 26px; font-weight: 700; margin-top: 6px; color: #0f172a; }
.mt { margin-top: 16px; }
.explain { line-height: 1.9; padding-left: 18px; }
</style>

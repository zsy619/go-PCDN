<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { useTasksStore } from '@/stores/tasks'
import { formatBytes, formatTime, statusColor } from '@/utils/format'
import { TasksApi } from '@/api/tasks'
import { REGION_COLORS, REGION_NAMES } from '@/utils/earth'
import type { Assignment, Task } from '@/types/task'

const store = useTasksStore()
const showDialog = ref(false)
const filterStatus = ref<string>('')
const filterRegion = ref<string>('')

const form = ref({
  url: '',
  bytes: 1048576,
  priority: 5,
  pref_region: 'cn-east',
  replicas: 2
})

const detailVisible = ref(false)
const detailTask = ref<Task | null>(null)
const detailAsgns = ref<Assignment[]>([])
const detailReplicas = ref<any[]>([])
const detailAgg = ref<any>({})
const detailLoading = ref(false)
const expandedRep = ref<number | null>(null)
function repStatusType(s: string): string {
  return ({ assigned: 'info', pulling: 'warning', caching: 'warning', serving: 'primary', done: 'success', failed: 'danger' } as any)[s] || 'info'
}
function evTypeTagType(t: string): string {
  return ({ assigned: 'info', pulling: 'warning', caching: 'warning', serving: 'primary', done: 'success', failed: 'danger' } as any)[t] || 'info'
}

const viewMode = ref<'list' | 'gantt'>('list')

onMounted(() => store.refresh())

async function submit() {
  if (!form.value.url) {
    ElMessage.warning('请填写 URL')
    return
  }
  await store.create({
    url: form.value.url,
    bytes: Number(form.value.bytes),
    priority: Number(form.value.priority),
    pref_region: form.value.pref_region,
    replicas: Number(form.value.replicas)
  })
  ElMessage.success('任务已创建，等待调度器分配')
  showDialog.value = false
  form.value = { url: '', bytes: 1048576, priority: 5, pref_region: 'cn-east', replicas: 2 }
}

async function openDetail(t: Task) {
  detailTask.value = t
  detailLoading.value = true
  detailVisible.value = true
  try {
    const r: any = await TasksApi.get(t.id)
    detailAsgns.value = r.assignments || []
    detailReplicas.value = r.replicas || []
    detailAgg.value = r.replica_agg || {}
  } finally {
    detailLoading.value = false
  }
}

const filteredTasks = computed(() => {
  let list = store.tasks.slice()
  if (filterStatus.value) list = list.filter(t => t.status === filterStatus.value)
  if (filterRegion.value) list = list.filter(t => t.pref_region === filterRegion.value)
  return list.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
})

const stats = computed(() => {
  const s = { pending: 0, dispatching: 0, running: 0, succeeded: 0, failed: 0, total: store.tasks.length }
  for (const t of store.tasks) (s as any)[t.status]++
  return s
})

// 甘特图：按 created_at 起始，replicas*250ms 为估算执行时间
function ganttStart(t: Task): number {
  return new Date(t.created_at).getTime()
}
function ganttWidth(t: Task): number {
  const base = 1500 + t.bytes / (1024 * 1024) * 80 // 1.5s + 80ms per MB
  const repl = Math.max(1, t.replicas)
  return base * Math.min(3, repl)
}
function ganttProgress(t: Task): number {
  if (t.replicas === 0) return 0
  return Math.round((t.total_succeeded / t.replicas) * 100)
}
function ganttColor(t: Task): string {
  if (t.status === 'succeeded') return '#10b981'
  if (t.status === 'failed') return '#ef4444'
  if (t.status === 'pending') return '#94a3b8'
  if (t.status === 'dispatching') return '#f59e0b'
  return '#3b82f6'
}
function ganttClass(t: Task): string {
  if (t.status === 'succeeded') return 'gantt-bar gantt-success'
  if (t.status === 'failed') return 'gantt-bar gantt-failed'
  if (t.status === 'pending') return 'gantt-bar gantt-pending'
  return 'gantt-bar gantt-running'
}

function regionLabel(r: string) { return REGION_NAMES[r] || r || '不限' }
function regionColor(r: string) {
  const c = REGION_COLORS[r] ?? REGION_COLORS.unknown
  return '#' + c.toString(16).padStart(6, '0')
}
</script>

<template>
  <div>
    <el-row :gutter="14">
      <el-col :span="24">
        <el-card>
          <div class="stats-row">
            <div class="stat-pill">
              <span class="lbl">总任务</span>
              <span class="val">{{ stats.total }}</span>
            </div>
            <div class="stat-pill pending">
              <span class="lbl">待处理</span>
              <span class="val">{{ stats.pending }}</span>
            </div>
            <div class="stat-pill warn">
              <span class="lbl">调度中</span>
              <span class="val">{{ stats.dispatching }}</span>
            </div>
            <div class="stat-pill primary">
              <span class="lbl">运行中</span>
              <span class="val">{{ stats.running }}</span>
            </div>
            <div class="stat-pill success">
              <span class="lbl">已完成</span>
              <span class="val">{{ stats.succeeded }}</span>
            </div>
            <div class="stat-pill danger">
              <span class="lbl">失败</span>
              <span class="val">{{ stats.failed }}</span>
            </div>
            <div style="margin-left:auto;display:flex;gap:8px">
              <el-radio-group v-model="viewMode" size="small">
                <el-radio-button value="list">📋 列表</el-radio-button>
                <el-radio-button value="gantt">📊 甘特</el-radio-button>
              </el-radio-group>
              <el-select v-model="filterStatus" placeholder="状态" clearable size="small" style="width:120px">
                <el-option label="待处理" value="pending" />
                <el-option label="调度中" value="dispatching" />
                <el-option label="运行中" value="running" />
                <el-option label="已完成" value="succeeded" />
                <el-option label="失败" value="failed" />
              </el-select>
              <el-select v-model="filterRegion" placeholder="地域" clearable size="small" style="width:120px">
                <el-option label="不限" value="" />
                <el-option label="华东" value="cn-east" />
                <el-option label="华北" value="cn-north" />
                <el-option label="华南" value="cn-south" />
                <el-option label="海外" value="global" />
              </el-select>
              <el-button @click="store.refresh()">🔄 刷新</el-button>
              <el-button type="primary" @click="showDialog = true">+ 新建</el-button>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="14" class="mt-14">
      <el-col :span="24">
        <el-card v-if="viewMode === 'list'">
          <template #header><strong>📋 任务列表（{{ filteredTasks.length }}）</strong></template>
          <el-table :data="filteredTasks.slice(0, 80)" stripe v-loading="store.loading" max-height="560">
            <el-table-column prop="id" label="ID" width="170">
              <template #default="{ row }">
                <span class="mono clickable" @click="openDetail(row)">{{ row.id.slice(0, 18) }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="url" label="URL" show-overflow-tooltip>
              <template #default="{ row }">
                <span class="url-cell">{{ row.url }}</span>
              </template>
            </el-table-column>
            <el-table-column label="大小" width="100">
              <template #default="{ row }">{{ formatBytes(row.bytes) }}</template>
            </el-table-column>
            <el-table-column prop="priority" label="P" width="60" />
            <el-table-column label="地域" width="80">
              <template #default="{ row }">
                <span :style="{ color: regionColor(row.pref_region) }">{{ regionLabel(row.pref_region) }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="replicas" label="副本" width="60" />
            <el-table-column label="进度" width="160">
              <template #default="{ row }">
                <el-progress
                  :percentage="row.replicas > 0 ? Math.round((row.total_succeeded / row.replicas) * 100) : 0"
                  :stroke-width="6" :show-text="false" :color="row.status === 'succeeded' ? '#10b981' : '#3b82f6'" />
                <span style="font-size:11px;color:#64748b;margin-left:6px">
                  {{ row.total_succeeded }}/{{ row.replicas }}
                </span>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="110">
              <template #default="{ row }">
                <el-tag :type="statusColor(row.status) as any" size="small">{{ row.status }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="创建时间" width="170">
              <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
            </el-table-column>
            <el-table-column label="操作" width="80" fixed="right">
              <template #default="{ row }">
                <el-button link size="small" type="primary" @click="openDetail(row)">详情</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>

        <el-card v-else>
          <template #header>
            <div class="hdr">
              <strong>📊 任务执行甘特图</strong>
              <span class="hint">最近 30 条 · 按创建时间排序 · 颜色 = 状态</span>
            </div>
          </template>
          <div class="gantt">
            <div class="gantt-header">
              <div class="gantt-label">任务 ID</div>
              <div class="gantt-timeline">
                <span class="gantt-tick">-3s</span>
                <span class="gantt-tick">-2s</span>
                <span class="gantt-tick">-1s</span>
                <span class="gantt-tick gantt-now">now</span>
                <span class="gantt-tick">+1s</span>
                <span class="gantt-tick">+2s</span>
                <span class="gantt-tick">+3s</span>
                <span class="gantt-tick">+4s</span>
              </div>
            </div>
            <div v-for="t in filteredTasks.slice(0, 30)" :key="t.id" class="gantt-row">
              <div class="gantt-label">
                <span class="mono">{{ t.id.slice(0, 14) }}</span>
                <span class="gantt-url">{{ t.url.slice(0, 20) }}</span>
              </div>
              <div class="gantt-track">
                <div :class="ganttClass(t)"
                  :style="{ width: Math.min(95, ganttWidth(t) / 80) + '%' }">
                  <div class="gantt-progress" :style="{ width: ganttProgress(t) + '%' }"></div>
                  <span class="gantt-text">
                    {{ t.total_succeeded }}/{{ t.replicas }} · {{ ganttProgress(t) }}%
                  </span>
                </div>
              </div>
            </div>
            <el-empty v-if="!filteredTasks.length" description="暂无任务" />
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog v-model="showDialog" title="新建任务" width="500px">
      <el-form :model="form" label-width="120px">
        <el-form-item label="URL">
          <el-input v-model="form.url" placeholder="https://example.com/file.mp4" />
        </el-form-item>
        <el-form-item label="大小(bytes)">
          <el-input-number v-model="form.bytes" :min="1024" :step="1024*1024" />
        </el-form-item>
        <el-form-item label="优先级">
          <el-input-number v-model="form.priority" :min="1" :max="10" />
        </el-form-item>
        <el-form-item label="期望地域">
          <el-select v-model="form.pref_region">
            <el-option label="不限" value="" />
            <el-option label="华东" value="cn-east" />
            <el-option label="华北" value="cn-north" />
            <el-option label="华南" value="cn-south" />
            <el-option label="海外" value="global" />
          </el-select>
        </el-form-item>
        <el-form-item label="副本数">
          <el-input-number v-model="form.replicas" :min="1" :max="5" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
        <el-button type="primary" @click="submit">创建</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="detailVisible" title="任务详情" size="500px" direction="rtl">
      <div v-if="detailTask" class="detail-pane">
        <h3>{{ detailTask.url }}</h3>
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="ID" :span="2">
            <span class="mono">{{ detailTask.id }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="大小">{{ formatBytes(detailTask.bytes) }}</el-descriptions-item>
          <el-descriptions-item label="优先级">{{ detailTask.priority }}</el-descriptions-item>
          <el-descriptions-item label="地域">
            <span :style="{ color: regionColor(detailTask.pref_region) }">
              {{ regionLabel(detailTask.pref_region) }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item label="副本">{{ detailTask.replicas }}</el-descriptions-item>
          <el-descriptions-item label="已分">{{ detailTask.total_assigned }}</el-descriptions-item>
          <el-descriptions-item label="成功">
            <span style="color:#10b981;font-weight:700">{{ detailTask.total_succeeded }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="失败">
            <span style="color:#ef4444;font-weight:700">{{ detailTask.total_failed }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="状态" :span="2">
            <el-tag :type="statusColor(detailTask.status) as any">{{ detailTask.status }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="创建" :span="2">{{ formatTime(detailTask.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="完成" :span="2">{{ formatTime(detailTask.finished_at) }}</el-descriptions-item>
        </el-descriptions>

        <h4 class="mt-14">📦 副本执行流水 <span class="hint">{{ detailAgg.total_replicas || 0 }} 个副本</span></h4>
        <div v-loading="detailLoading" class="rep-kpis">
          <div class="rep-kpi total"><div class="rk-val">{{ detailAgg.total_replicas || 0 }}</div><div class="rk-lbl">总副本</div></div>
          <div class="rep-kpi"><div class="rk-val" style="color:#3b82f6">{{ detailAgg.active_replicas || 0 }}</div><div class="rk-lbl">活跃</div></div>
          <div class="rep-kpi"><div class="rk-val" style="color:#10b981">{{ detailAgg.succeeded_replicas || 0 }}</div><div class="rk-lbl">成功</div></div>
          <div class="rep-kpi"><div class="rk-val" style="color:#ef4444">{{ detailAgg.failed_replicas || 0 }}</div><div class="rk-lbl">失败</div></div>
          <div class="rep-kpi">
            <div class="rk-val">{{ detailAgg.avg_duration_ms > 0 ? (detailAgg.avg_duration_ms/1000).toFixed(1) + 's' : '—' }}</div>
            <div class="rk-lbl">平均耗时</div>
          </div>
          <div class="rep-kpi">
            <div class="rk-val">{{ detailAgg.avg_throughput_mbps > 0 ? detailAgg.avg_throughput_mbps.toFixed(1) + 'Mbps' : '—' }}</div>
            <div class="rk-lbl">平均吞吐</div>
          </div>
          <div class="rep-kpi wide">
            <div class="rk-val">{{ formatBytes(detailAgg.total_bytes || 0) }}</div>
            <div class="rk-lbl">累计流量</div>
          </div>
        </div>

        <div v-if="!detailReplicas.length && !detailLoading" class="empty">该任务暂无副本</div>
        <div v-for="(rep, idx) in detailReplicas" :key="rep.assignment.id" class="replica-card" :class="'rep-' + rep.assignment.status">
          <div class="rep-header" @click="expandedRep = expandedRep === idx ? null : idx">
            <div class="rep-idx">#{{ rep.replica_index }}</div>
            <div class="rep-node">
              <span class="rn-name">{{ rep.node_name || rep.assignment.node_id.slice(0, 12) }}</span>
              <span class="rn-region" :style="{ color: regionColor(rep.node_region) }">{{ regionLabel(rep.node_region) }}</span>
            </div>
            <div class="rep-status">
              <el-tag size="small" :type="repStatusType(rep.assignment.status) as any">{{ rep.assignment.status }}</el-tag>
            </div>
            <div class="rep-progress">
              <el-progress :percentage="rep.assignment.progress" :stroke-width="6" />
            </div>
            <div class="rep-metrics">
              <span v-if="rep.assignment.throughput_mbps > 0" class="rm-bw">{{ rep.assignment.throughput_mbps.toFixed(1) }} Mbps</span>
              <span v-if="rep.elapsed_ms > 0" class="rm-dur">{{ (rep.elapsed_ms/1000).toFixed(1) }}s</span>
              <span class="rm-evt">{{ rep.event_count }} 事件</span>
            </div>
            <div class="rep-toggle">{{ expandedRep === idx ? '▼' : '▶' }}</div>
          </div>
          <div v-if="expandedRep === idx" class="rep-events">
            <div class="ev-flow">
              <div v-for="(e, i) in rep.events" :key="e.id" class="ev-step" :class="'ev-' + e.event_type">
                <div class="ev-dot"></div>
                <div class="ev-content">
                  <div class="ev-header">
                    <el-tag size="small" :type="evTypeTagType(e.event_type) as any">{{ e.event_type }}</el-tag>
                    <span class="ev-time">{{ formatTime(e.at) }}</span>
                    <span class="ev-progress">进度 {{ e.progress }}%</span>
                  </div>
                  <div class="ev-meta">
                    <span>{{ formatBytes(e.bytes) }}</span>
                    <span v-if="e.throughput_mbps > 0">{{ e.throughput_mbps.toFixed(2) }} Mbps</span>
                    <span v-if="e.note" style="color:#ef4444">⚠ {{ e.note }}</span>
                  </div>
                </div>
                <div v-if="i < rep.events.length - 1" class="ev-line"></div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </el-drawer>
  </div>
</template>

<style scoped>
.mt-14 { margin-top: 14px; }
.stats-row { display: flex; gap: 12px; align-items: center; flex-wrap: wrap; }
.stat-pill {
  display: flex; flex-direction: column; align-items: center;
  padding: 8px 16px; border-radius: 8px;
  background: #f8fafc; border: 1px solid #e2e8f0;
}
.stat-pill .lbl { font-size: 11px; color: #64748b; }
.stat-pill .val { font-size: 22px; font-weight: 700; font-family: ui-monospace, monospace; color: #0f172a; }
.stat-pill.pending { background: #f1f5f9; }
.stat-pill.warn { background: #fef3c7; }
.stat-pill.warn .val { color: #f59e0b; }
.stat-pill.primary { background: #dbeafe; }
.stat-pill.primary .val { color: #2563eb; }
.stat-pill.success { background: #dcfce7; }
.stat-pill.success .val { color: #16a34a; }
.stat-pill.danger { background: #fee2e2; }
.stat-pill.danger .val { color: #dc2626; }

.hdr { display: flex; justify-content: space-between; align-items: center; }
.hint { font-size: 11px; color: #94a3b8; font-weight: normal; }

.mono { font-family: ui-monospace, monospace; font-size: 11px; }
.clickable { cursor: pointer; color: #2563eb; }
.clickable:hover { text-decoration: underline; }
.url-cell { font-size: 12px; }

.gantt { padding: 12px 0; }
.gantt-header { display: grid; grid-template-columns: 220px 1fr; gap: 12px; padding-bottom: 6px; border-bottom: 1px solid #e2e8f0; margin-bottom: 6px; }
.gantt-label { font-size: 11px; color: #94a3b8; font-weight: 600; font-family: ui-monospace, monospace; }
.gantt-timeline { display: flex; justify-content: space-between; font-size: 10px; color: #94a3b8; font-family: ui-monospace, monospace; }
.gantt-tick { flex: 1; text-align: center; padding: 2px 0; }
.gantt-now { color: #2563eb; font-weight: 700; }
.gantt-row { display: grid; grid-template-columns: 220px 1fr; gap: 12px; padding: 6px 0; align-items: center; border-bottom: 1px dashed #f1f5f9; }
.gantt-row:hover { background: #f8fafc; }
.gantt-label { display: flex; flex-direction: column; gap: 2px; font-size: 11px; overflow: hidden; }
.gantt-url { color: #64748b; font-size: 10px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.gantt-track { position: relative; height: 22px; background: #f8fafc; border-radius: 4px; overflow: hidden; }
.gantt-bar {
  position: absolute; top: 0; left: 0; height: 100%;
  border-radius: 4px; padding: 0 8px;
  display: flex; align-items: center;
  min-width: 60px; transition: width 0.5s ease;
  background: #3b82f6;
}
.gantt-bar.gantt-success { background: linear-gradient(90deg, #34d399, #10b981); }
.gantt-bar.gantt-failed { background: linear-gradient(90deg, #fb7185, #ef4444); }
.gantt-bar.gantt-pending { background: linear-gradient(90deg, #cbd5e1, #94a3b8); }
.gantt-bar.gantt-running { background: linear-gradient(90deg, #60a5fa, #3b82f6); }
.gantt-progress { position: absolute; left: 0; top: 0; bottom: 0; background: rgba(255,255,255,0.25); border-radius: 4px; transition: width 0.3s; }
.gantt-text { position: relative; font-size: 10px; color: #fff; font-family: ui-monospace, monospace; font-weight: 600; white-space: nowrap; }

.detail-pane { padding: 0 8px; }
.detail-pane h3 { margin: 0 0 12px 0; font-size: 14px; word-break: break-all; }


.hint { color: #94a3b8; font-size: 11px; font-weight: normal; }
.mt-14 { margin-top: 14px; }

/* === 副本汇总 KPI === */
.rep-kpis { display: grid; grid-template-columns: repeat(7, 1fr); gap: 6px; margin-bottom: 12px; }
.rep-kpi { background: linear-gradient(135deg, #f8fafc 0%, #f1f5f9 100%); border: 1px solid #e2e8f0; border-radius: 6px; padding: 8px 4px; text-align: center; }
.rep-kpi.total { background: linear-gradient(135deg, #dbeafe 0%, #bfdbfe 100%); border-color: #3b82f6; }
.rep-kpi.wide { grid-column: span 1; }
.rk-val { font-size: 16px; font-weight: 800; font-family: ui-monospace, monospace; color: #0f172a; }
.rep-kpi.total .rk-val { color: #2563eb; }
.rk-lbl { font-size: 10px; color: #94a3b8; margin-top: 2px; }

/* === 副本卡片 === */
.replica-card { border: 1px solid #e2e8f0; border-radius: 6px; margin-bottom: 8px; background: #fff; overflow: hidden; }
.replica-card.rep-done { border-left: 4px solid #10b981; }
.replica-card.rep-failed { border-left: 4px solid #ef4444; }
.replica-card.rep-pulling, .replica-card.rep-caching { border-left: 4px solid #f59e0b; }
.replica-card.rep-serving { border-left: 4px solid #3b82f6; }
.replica-card.rep-assigned { border-left: 4px solid #94a3b8; }

.rep-header { display: grid; grid-template-columns: 32px 1fr 90px 140px 140px 24px; gap: 10px; align-items: center; padding: 8px 10px; cursor: pointer; user-select: none; }
.rep-header:hover { background: #f8fafc; }
.rep-idx { font-size: 14px; font-weight: 800; color: #3b82f6; font-family: ui-monospace, monospace; text-align: center; }
.rep-node { display: flex; flex-direction: column; }
.rn-name { font-weight: 700; color: #0f172a; font-size: 13px; }
.rn-region { font-size: 10px; margin-top: 1px; }
.rep-progress :deep(.el-progress__text) { font-size: 11px !important; }
.rep-metrics { display: flex; gap: 8px; font-size: 11px; font-family: ui-monospace, monospace; color: #475569; }
.rm-bw { color: #3b82f6; }
.rm-dur { color: #64748b; }
.rm-evt { color: #94a3b8; }
.rep-toggle { color: #94a3b8; text-align: center; }

/* === 事件流时间轴 === */
.rep-events { padding: 8px 16px 12px 32px; background: #f8fafc; border-top: 1px solid #e2e8f0; }
.ev-flow { padding: 0; }
.ev-step { position: relative; padding: 4px 0 12px 24px; min-height: 40px; }
.ev-dot { position: absolute; left: 6px; top: 8px; width: 10px; height: 10px; border-radius: 50%; background: #cbd5e1; border: 2px solid #fff; box-shadow: 0 0 0 2px #cbd5e1; }
.ev-line { position: absolute; left: 10px; top: 18px; bottom: 0; width: 2px; background: #e2e8f0; }
.ev-assigned .ev-dot { background: #94a3b8; box-shadow: 0 0 0 2px #94a3b8; }
.ev-pulling .ev-dot { background: #f59e0b; box-shadow: 0 0 0 2px #f59e0b; }
.ev-caching .ev-dot { background: #f59e0b; box-shadow: 0 0 0 2px #f59e0b; }
.ev-serving .ev-dot { background: #3b82f6; box-shadow: 0 0 0 2px #3b82f6; }
.ev-done .ev-dot { background: #10b981; box-shadow: 0 0 0 2px #10b981; }
.ev-failed .ev-dot { background: #ef4444; box-shadow: 0 0 0 2px #ef4444; }
.ev-content { background: #fff; padding: 6px 10px; border-radius: 4px; border-left: 3px solid #cbd5e1; }
.ev-header { display: flex; gap: 8px; align-items: center; margin-bottom: 3px; }
.ev-time { font-family: ui-monospace, monospace; font-size: 10px; color: #64748b; }
.ev-progress { font-family: ui-monospace, monospace; font-size: 10px; color: #0f172a; font-weight: 700; }
.ev-meta { display: flex; gap: 10px; font-size: 10px; color: #475569; font-family: ui-monospace, monospace; }
.empty { color: #94a3b8; font-size: 12px; padding: 20px; text-align: center; }

</style>

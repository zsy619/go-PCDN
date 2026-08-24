<template>
  <div class="scheduling-page">
    <div class="header">
      <div>
        <h2>🎯 调度智能 · M2</h2>
        <p class="subtitle">实时调度决策 / 节点评分雷达 / 智能监控</p>
      </div>
      <div class="header-right">
        <el-tag type="success" effect="dark" round>
          ● {{ agents.length }} NODES
        </el-tag>
        <el-tag type="warning" effect="dark" round>
          ⚡ {{ decisions.length }} DECISIONS
        </el-tag>
        <el-button size="small" type="primary" :loading="loading" @click="refreshAll">
          🔄 刷新
        </el-button>
      </div>
    </div>

    <el-row :gutter="14">
      <el-col :span="14">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>📊 节点评分雷达（M2 实时打分）</span>
              <span class="hint">基于最近一次决策的 5 维评分</span>
            </div>
          </template>
          <div class="radar-grid">
            <div v-for="(a, i) in agents" :key="a.name" class="radar-cell">
              <NodeRadar :agent="a" :score="scoreOf(a.name)" :picked="isPicked(a.name)" />
            </div>
          </div>
        </el-card>

        <el-card shadow="hover" class="mt-14">
          <template #header>
            <div class="card-header">
              <span>📜 调度决策时间线</span>
              <span class="hint">最近 50 条（按时间倒序）</span>
            </div>
          </template>
          <div class="decision-list">
            <div v-for="(d, i) in decisions.slice().reverse()" :key="d.task_id + i" class="decision-row">
              <div class="d-time">{{ formatTime(d.at) }}</div>
              <div class="d-info">
                <div class="d-task">
                  <span class="d-url">{{ shortUrl(d.url) }}</span>
                  <el-tag size="small" :type="regionTagType(d.pref_region)" effect="plain">
                    {{ regionLabel(d.pref_region) }}
                  </el-tag>
                </div>
                <div class="d-meta">
                  <span class="tid">{{ d.task_id.slice(0, 18) }}</span>
                </div>
              </div>
              <div class="d-picks">
                <div v-for="p in d.picks" :key="p.node_id" class="pick-chip picked">
                  <span class="p-name">{{ p.node_name }}</span>
                  <span class="p-score">{{ p.total.toFixed(2) }}</span>
                </div>
                <div v-for="p in d.skipped" :key="p.node_id + 's'" class="pick-chip skipped">
                  <span class="p-name">{{ p.node_name }}</span>
                  <span class="p-score">{{ p.total.toFixed(2) }}</span>
                </div>
              </div>
            </div>
            <el-empty v-if="!decisions.length" description="暂无调度决策" />
          </div>
        </el-card>
      </el-col>

      <el-col :span="10">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>🧠 算法说明</span>
            </div>
          </template>
          <div class="formula">
            <div class="formula-line">
              <code>score = 2·sameRegion + 3·freeRatio + 1·onlineRate − 2·load + 0.5·(bw/100)</code>
            </div>
            <ul class="legend-list">
              <li><b style="color:#10b981">+2.0</b> 同地域命中（prefRegion 匹配）</li>
              <li><b style="color:#3b82f6">+3.0</b> × 节点空闲率 (freeCapacity / totalCapacity)</li>
              <li><b style="color:#6366f1">+1.0</b> × 在线率 (0~1)</li>
              <li><b style="color:#f59e0b">−2.0</b> × 负载 (activeTasks/10, clamp 0~1)</li>
              <li><b style="color:#8b5cf6">+0.5</b> × 上行带宽/100 Mbps</li>
            </ul>
          </div>
        </el-card>

        <el-card shadow="hover" class="mt-14">
          <template #header>
            <div class="card-header">
              <span>📦 待调度任务</span>
              <span class="hint">{{ activeTasks.length }} 进行中</span>
            </div>
          </template>
          <el-table :data="activeTasks.slice(0, 20)" size="small" :show-header="true" max-height="420">
            <el-table-column prop="id" label="任务 ID" width="120">
              <template #default="{ row }">
                <span class="mono">{{ row.id.slice(0, 16) }}</span>
              </template>
            </el-table-column>
            <el-table-column label="大小" width="60">
              <template #default="{ row }">
                {{ formatMB(row.bytes) }}
              </template>
            </el-table-column>
            <el-table-column label="副本" width="50">
              <template #default="{ row }">
                {{ row.replicas }}
              </template>
            </el-table-column>
            <el-table-column label="地域" width="70">
              <template #default="{ row }">
                <el-tag size="small" effect="plain" :type="regionTagType(row.pref_region)">
                  {{ regionLabel(row.pref_region) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <el-tag size="small" :type="statusType(row.status)">{{ statusLabel(row.status) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="进度">
              <template #default="{ row }">
                <el-progress
                  :percentage="progressPct(row)"
                  :stroke-width="6"
                  :show-text="false"
                />
                <span class="muted">{{ row.total_succeeded }}/{{ row.replicas }}</span>
              </template>
            </el-table-column>
          </el-table>
        </el-card>

        <el-card shadow="hover" class="mt-14">
          <template #header>
            <div class="card-header">
              <span>📈 实时调度吞吐</span>
            </div>
          </template>
          <div class="stats-grid">
            <div class="s-item">
              <div class="s-val">{{ overview.online_nodes || 0 }}</div>
              <div class="s-lbl">在线节点</div>
            </div>
            <div class="s-item">
              <div class="s-val">{{ overview.active_tasks || 0 }}</div>
              <div class="s-lbl">活跃任务</div>
            </div>
            <div class="s-item">
              <div class="s-val">{{ decisions.length }}</div>
              <div class="s-lbl">缓存决策</div>
            </div>
            <div class="s-item">
              <div class="s-val">{{ pickRate }}%</div>
              <div class="s-lbl">命中率</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { ElMessage } from 'element-plus'
import { AgentsApi } from '@/api/agents'
import { DecisionsApi } from '@/api/decisions'
import { REGION_COLORS, REGION_NAMES } from '@/utils/earth'
import type { Metrics } from '@/types/agent'
import type { DecisionLog, ScoreBreakdown } from '@/api/decisions'
import NodeRadar from '@/components/NodeRadar.vue'

const agents = ref<Metrics[]>([])
const decisions = ref<DecisionLog[]>([])
const overview = ref<any>({})
const activeTasks = ref<any[]>([])
const loading = ref(false)

let agentsTimer: number | undefined
let decisionsTimer: number | undefined

function scoreOf(name: string): ScoreBreakdown | undefined {
  // 从最近一次同地域决策中查找
  for (let i = decisions.value.length - 1; i >= 0; i--) {
    const d = decisions.value[i]
    const all = [...d.picks, ...d.skipped]
    const hit = all.find(p => p.node_name === name)
    if (hit) return hit
  }
  return undefined
}

function isPicked(name: string): boolean {
  // 最近 5 次决策被选中的次数 >= 半数
  let cnt = 0
  const N = 5
  const recent = decisions.value.slice(-N)
  for (const d of recent) {
    if (d.picks.some(p => p.node_name === name)) cnt++
  }
  return cnt >= Math.ceil(N / 2)
}

const pickRate = computed(() => {
  if (decisions.value.length === 0) return 0
  let totalPicks = 0
  let totalSlots = 0
  for (const d of decisions.value) totalPicks += d.picks.length
  for (const d of decisions.value) totalSlots += d.picks.length + d.skipped.length
  if (totalSlots === 0) return 0
  // 命中：每个 picked 都满足 same_region_hit 或 total >= 平均
  let hits = 0
  for (const d of decisions.value) {
    for (const p of d.picks) {
      if (p.same_region_hit || p.total > 4.0) hits++
    }
  }
  return totalPicks > 0 ? Math.round((hits / totalPicks) * 100) : 0
})

function formatTime(iso: string): string {
  const d = new Date(iso)
  return d.toTimeString().slice(0, 8)
}
function shortUrl(u: string): string {
  return u.length > 30 ? u.slice(0, 28) + '…' : u
}
function formatMB(b: number): string {
  if (b >= 1024 * 1024) return (b / 1024 / 1024).toFixed(1) + 'MB'
  if (b >= 1024) return (b / 1024).toFixed(0) + 'KB'
  return b + 'B'
}
function progressPct(row: any): number {
  if (row.replicas === 0) return 0
  return Math.round((row.total_succeeded / row.replicas) * 100)
}
function regionLabel(r: string): string {
  return REGION_NAMES[r] || r || '不限'
}
function regionTagType(r: string): 'primary' | 'success' | 'warning' | 'info' {
  if (r === 'cn-east' || r === 'cn-north') return 'success'
  if (r === 'cn-south') return 'warning'
  if (r === 'global') return 'primary'
  return 'info'
}
function statusType(s: string): 'info' | 'primary' | 'success' | 'warning' | 'danger' {
  if (s === 'succeeded') return 'success'
  if (s === 'failed') return 'danger'
  if (s === 'running') return 'primary'
  if (s === 'pending') return 'info'
  if (s === 'dispatching') return 'warning'
  return 'info'
}
function statusLabel(s: string): string {
  return { pending: '待处理', dispatching: '调度中', running: '运行中', succeeded: '已完成', failed: '失败' }[s] || s
}

async function refreshAll() {
  loading.value = true
  try {
    const [list, decs, ov, tasks] = await Promise.all([
      AgentsApi.all(),
      DecisionsApi.recent(),
      fetch('/api/v1/stats/overview', { headers: { 'X-PCDN-Token': 'admin-demo-token' } }).then(r => r.json()).then(j => j.data),
      fetch('/api/v1/tasks', { headers: { 'X-PCDN-Token': 'admin-demo-token' } }).then(r => r.json()).then(j => j.data),
    ])
    agents.value = list
    decisions.value = decs
    overview.value = ov
    activeTasks.value = tasks.filter((t: any) => t.status === 'pending' || t.status === 'dispatching' || t.status === 'running')
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  refreshAll()
  agentsTimer = window.setInterval(() => AgentsApi.all().then(l => agents.value = l), 3000)
  decisionsTimer = window.setInterval(refreshAll, 5000)
})
onBeforeUnmount(() => {
  if (agentsTimer) clearInterval(agentsTimer)
  if (decisionsTimer) clearInterval(decisionsTimer)
})
</script>

<style scoped>
.scheduling-page { padding: 16px; min-height: calc(100vh - 80px); }
.header { display: flex; justify-content: space-between; align-items: flex-end; margin-bottom: 14px; }
.header h2 { margin: 0 0 4px 0; }
.subtitle { margin: 0; color: #64748b; font-size: 12px; }
.header-right { display: flex; gap: 8px; align-items: center; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.hint { color: #94a3b8; font-size: 11px; font-weight: normal; }
.mt-14 { margin-top: 14px; }

.radar-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 12px; }
.radar-cell { background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%); border-radius: 8px; padding: 8px; }

.formula { padding: 8px 0; }
.formula-line {
  background: #0f172a; color: #10b981; padding: 12px;
  border-radius: 6px; font-family: ui-monospace, monospace; font-size: 12px;
  margin-bottom: 12px; overflow-x: auto;
}
.legend-list { list-style: none; padding: 0; margin: 0; font-size: 12px; line-height: 1.8; }
.legend-list li { padding-left: 0; }

.decision-list { max-height: 540px; overflow-y: auto; }
.decision-row {
  display: grid; grid-template-columns: 80px 1fr 2fr;
  gap: 12px; padding: 8px 4px; border-bottom: 1px dashed #e2e8f0;
  align-items: center;
}
.decision-row:hover { background: #f8fafc; }
.d-time { color: #64748b; font-family: ui-monospace, monospace; font-size: 11px; }
.d-url { font-size: 12px; color: #0f172a; font-weight: 500; margin-right: 6px; }
.tid { font-family: ui-monospace, monospace; font-size: 10px; color: #94a3b8; }
.d-picks { display: flex; flex-wrap: wrap; gap: 4px; }
.pick-chip {
  display: inline-flex; align-items: center; gap: 4px;
  padding: 2px 6px; border-radius: 10px; font-size: 11px;
  font-family: ui-monospace, monospace;
}
.pick-chip.picked { background: #dcfce7; color: #16a34a; border: 1px solid #86efac; }
.pick-chip.skipped { background: #f1f5f9; color: #64748b; border: 1px solid #cbd5e1; opacity: 0.7; }
.p-score { font-weight: 700; }

.stats-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.s-item {
  background: linear-gradient(135deg, #f8fafc 0%, #f1f5f9 100%);
  border: 1px solid #e2e8f0; border-radius: 6px;
  padding: 12px; text-align: center;
}
.s-val { font-size: 24px; font-weight: 700; color: #0f172a; font-family: ui-monospace, monospace; }
.s-lbl { font-size: 11px; color: #64748b; margin-top: 2px; }

.mono { font-family: ui-monospace, monospace; font-size: 11px; }
.muted { color: #94a3b8; font-size: 10px; margin-left: 6px; }
</style>

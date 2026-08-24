<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useNodesStore } from '@/stores/nodes'
import { REGION_COLORS, REGION_NAMES } from '@/utils/earth'
import { formatBytes, formatPercent, formatTime, statusColor } from '@/utils/format'
import HealthCell from '@/components/HealthCell.vue'
import { evalHealth } from '@/utils/health'

const store = useNodesStore()
const showDialog = ref(false)
const detailVisible = ref(false)
const viewTab = ref<'list' | 'realtime'>('list')
const realtimeNodes = ref<any[]>([])
const realtimeAgg = ref<any>({})
const realtimeLoading = ref(false)
const realtimeFilter = ref<'all' | 'live' | 'offline'>('all')
let realtimeTimer: number | undefined
const detailNode = ref<any>(null)
const detailAssignments = ref<any[]>([])
const loadingDetail = ref(false)
const detailStats = ref<any>({ total: 0, active: 0, succeeded: 0, failed: 0, success_rate: 0, avg_duration_ms: 0, avg_throughput_mbps: 0, by_status: {} })
const assignFilter = ref('all')
const eventsVisible = ref(false)
const eventsLoading = ref(false)
const eventsAsgnId = ref('')
const asgnEvents = ref<any[]>([])
const seeding = ref(false)

const form = ref({
  name: '',
  region: 'cn-east',
  isp: 'telecom',
  capacity_total_mb: 4096,
  tags: ''
})

async function loadRealtime() {
  realtimeLoading.value = true
  try {
    const r = await fetch('/api/v1/nodes/realtime', { headers: { 'X-PCDN-Token': 'admin-demo-token' } })
    const j = await r.json()
    if (j.code === 0) {
      realtimeNodes.value = j.data.nodes || []
      realtimeAgg.value = j.data.agg || {}
    }
  } catch (e) { /* ignore */ }
  realtimeLoading.value = false
}
const filteredRealtime = computed(() => {
  let list = realtimeNodes.value
  if (realtimeFilter.value === 'live') list = list.filter(n => n.is_live)
  if (realtimeFilter.value === 'offline') list = list.filter(n => !n.is_live)
  return list
})
function ageLabel(s: number): string {
  if (s < 60) return s + 's 前'
  if (s < 3600) return Math.round(s/60) + 'm 前'
  return Math.round(s/3600) + 'h 前'
}
function freeRatioColor(r: number): string {
  if (r > 0.5) return '#10b981'
  if (r > 0.2) return '#f59e0b'
  return '#ef4444'
}
onMounted(() => {
  store.refresh()
  loadRealtime()
  realtimeTimer = window.setInterval(loadRealtime, 3000)
})
onBeforeUnmount(() => {
  if (realtimeTimer) clearInterval(realtimeTimer)
})

async function submit() {
  if (!form.value.name) {
    ElMessage.warning('请填写节点名称')
    return
  }
  const payload = {
    name: form.value.name,
    region: form.value.region,
    isp: form.value.isp,
    capacity_total_mb: Number(form.value.capacity_total_mb),
    tags: form.value.tags.split(',').map(s => s.trim()).filter(Boolean)
  }
  await store.registerNode(payload)
  ElMessage.success('节点已注册（请用 cmd/agent 连接）')
  showDialog.value = false
  form.value = { name: '', region: 'cn-east', isp: 'telecom', capacity_total_mb: 4096, tags: '' }
}

async function remove(id: string) {
  await ElMessageBox.confirm('确定删除该节点?', '提示', { type: 'warning' })
  await store.removeNode(id)
  ElMessage.success('已删除')
}

async function loadDetail() {
  if (!detailNode.value) return
  loadingDetail.value = true
  try {
    const r = await fetch('/api/v1/nodes/' + detailNode.value.id + '/assignments?status=' + (assignFilter.value === 'active' ? '' : assignFilter.value) + '&limit=50', { headers: { 'X-PCDN-Token': 'admin-demo-token' } })
    const j = await r.json()
    if (j.code === 0) detailAssignments.value = j.data.list || []
    const r2 = await fetch('/api/v1/nodes/' + detailNode.value.id + '/assignments/stats', { headers: { 'X-PCDN-Token': 'admin-demo-token' } })
    const j2 = await r2.json()
    if (j2.code === 0) detailStats.value = j2.data || detailStats.value
  } catch (e) { /* ignore */ }
  loadingDetail.value = false
}
async function openDetail(node: any) {
  detailNode.value = node
  detailVisible.value = true
  await loadDetail()
}
async function openAsgnEvents(row: any) {
  eventsVisible.value = true
  eventsAsgnId.value = row.id.slice(0, 20)
  eventsLoading.value = true
  asgnEvents.value = []
  try {
    const r = await fetch('/api/v1/nodes/' + detailNode.value.id + '/events?limit=200', { headers: { 'X-PCDN-Token': 'admin-demo-token' } })
    const j = await r.json()
    if (j.code === 0) asgnEvents.value = (j.data.list || []).filter((e: any) => e.assignment_id === row.id).reverse()
  } catch (e) { /* ignore */ }
  eventsLoading.value = false
}
async function seedAssignments() {
  if (!detailNode.value) return
  seeding.value = true
  try {
    const r = await fetch('/api/v1/admin/seed-assignments?node_id=' + detailNode.value.id + '&count=20&hours=24', { method: 'POST', headers: { 'X-PCDN-Token': 'admin-demo-token' } })
    const j = await r.json()
    if (j.code === 0) ElMessage.success('注入 ' + j.data.created + ' 条分配')
    await loadDetail()
  } catch (e: any) { ElMessage.error(e.message) }
  seeding.value = false
}
const filteredAssignments = computed(() => {
  if (assignFilter.value === 'all') return detailAssignments.value
  if (assignFilter.value === 'active') return detailAssignments.value.filter(a => ['assigned','pulling','caching','serving'].includes(a.status))
  return detailAssignments.value.filter(a => a.status === assignFilter.value)
})
function asgnStatusType(s: string): string {
  return ({ assigned: 'info', pulling: 'warning', caching: 'warning', serving: 'primary', done: 'success', failed: 'danger' } as any)[s] || 'info'
}
function evTypeTagType(t: string): string {
  return ({ assigned: 'info', pulling: 'warning', caching: 'warning', serving: 'primary', done: 'success', failed: 'danger' } as any)[t] || 'info'
}

// 旧健康度函数已迁移到 utils/health.ts 的 evalHealth

function regionColor(name: string) {
  const c = REGION_COLORS[name] ?? REGION_COLORS.unknown
  return '#' + c.toString(16).padStart(6, '0')
}
function regionLabel(r: string) { return REGION_NAMES[r] || r }

const groupedAssignments = computed(() => {
  const groups: Record<string, any[]> = {}
  for (const a of detailAssignments.value) {
    if (!groups[a.status]) groups[a.status] = []
    groups[a.status].push(a)
  }
  return groups
})

// 全局健康度统计
const healthSummary = computed(() => {
  const buckets = {
    excellent: { count: 0, color: '#10b981', label: '优秀 ≥90' },
    good: { count: 0, color: '#3b82f6', label: '良好 75-89' },
    fair: { count: 0, color: '#f59e0b', label: '一般 60-74' },
    poor: { count: 0, color: '#fb923c', label: '较差 40-59' },
    critical: { count: 0, color: '#ef4444', label: '告警 <40' },
    offline: { count: 0, color: '#94a3b8', label: '离线' },
  } as Record<string, { count: number; color: string; label: string }>
  let totalScore = 0
  let validCount = 0
  for (const n of store.nodes) {
    const h = evalHealth(n)
    buckets[h.level].count++
    if (h.online) { totalScore += h.score; validCount++ }
  }
  const avg = validCount > 0 ? Math.round(totalScore / validCount) : 0
  const total = store.nodes.length || 1
  const offline = buckets.offline.count
  const overall = offline === store.nodes.length ? 'offline' :
    avg >= 90 ? 'excellent' : avg >= 75 ? 'good' : avg >= 60 ? 'fair' : avg >= 40 ? 'poor' : 'critical'
  const overallColor = buckets[overall].color
  const overallLabel = avg >= 90 ? '🟢 集群优秀' : avg >= 75 ? '🔵 集群良好' : avg >= 60 ? '🟡 集群一般' : avg >= 40 ? '🟠 集群告警' : '🔴 集群危险'
  return { buckets, avg, overall, overallColor, overallLabel, total, onlineRatio: validCount / total }
})

// 告警节点（健康度 < 60 或离线）
const alertNodes = computed(() => {
  return store.nodes
    .map(n => ({ node: n, health: evalHealth(n) }))
    .filter(x => !x.health.online || x.health.score < 60)
    .sort((a, b) => a.health.score - b.health.score)
})
</script>

<template>
  <div>
    <el-tabs v-model="viewTab" class="nodes-tabs">
      <el-tab-pane label="📋 节点列表" name="list" />
      <el-tab-pane label="📡 实时节点" name="realtime" />
    </el-tabs>

    <div v-show="viewTab === 'realtime'">
      <el-row :gutter="12" class="mb-12">
        <el-col :span="4"><div class="rt-kpi total"><div class="rtk-val">{{ realtimeAgg.total_nodes || 0 }}</div><div class="rtk-lbl">节点总数</div></div></el-col>
        <el-col :span="4"><div class="rt-kpi"><div class="rtk-val" style="color:#10b981">{{ realtimeAgg.online_nodes || 0 }}</div><div class="rtk-lbl">在线</div></div></el-col>
        <el-col :span="4"><div class="rt-kpi"><div class="rtk-val" style="color:#94a3b8">{{ realtimeAgg.offline_nodes || 0 }}</div><div class="rtk-lbl">离线</div></div></el-col>
        <el-col :span="4"><div class="rt-kpi"><div class="rtk-val" :style="{color: (realtimeAgg.avg_cpu||0) > 80 ? '#ef4444' : '#3b82f6'}">{{ (realtimeAgg.avg_cpu||0).toFixed(1) }}%</div><div class="rtk-lbl">平均 CPU</div></div></el-col>
        <el-col :span="4"><div class="rt-kpi"><div class="rtk-val">{{ (realtimeAgg.avg_mem||0).toFixed(1) }}%</div><div class="rtk-lbl">平均 MEM</div></div></el-col>
        <el-col :span="4"><div class="rt-kpi"><div class="rtk-val" style="color:#3b82f6">{{ (realtimeAgg.total_up_bw_mbps||0).toFixed(0) }}</div><div class="rtk-lbl">总上行 Mbps</div></div></el-col>
      </el-row>

      <el-card v-loading="realtimeLoading">
        <template #header>
          <div class="hdr">
            <strong>📡 实时节点状态（{{ filteredRealtime.length }} / {{ realtimeNodes.length }}）</strong>
            <div class="rt-filter">
              <el-radio-group v-model="realtimeFilter" size="small">
                <el-radio-button value="all">全部</el-radio-button>
                <el-radio-button value="live">仅在线</el-radio-button>
                <el-radio-button value="offline">仅离线</el-radio-button>
              </el-radio-group>
              <el-button size="small" @click="loadRealtime">🔄 刷新</el-button>
            </div>
          </div>
        </template>

        <el-table :data="filteredRealtime" stripe size="small" max-height="600">
          <el-table-column label="节点" width="160">
            <template #default="{ row }">
              <span class="dot" :style="{ background: regionColor(row.region) }"></span>
              <strong>{{ row.name }}</strong>
              <span style="font-size:10px;color:#94a3b8;margin-left:4px">{{ row.isp }}</span>
            </template>
          </el-table-column>
          <el-table-column label="地域" width="80">
            <template #default="{ row }">
              <span :style="{ color: regionColor(row.region) }">{{ regionLabel(row.region) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <el-tag size="small" :type="row.is_live ? 'success' : 'info'" effect="dark">
                {{ row.is_live ? '● LIVE' : '○ OFFLINE' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="心跳" width="90">
            <template #default="{ row }">
              <span style="font-family:ui-monospace,monospace;font-size:11px" :style="{color: row.age_seconds > 60 ? '#ef4444' : (row.age_seconds > 30 ? '#f59e0b' : '#10b981')}">
                {{ ageLabel(row.age_seconds) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="CPU" width="200">
            <template #default="{ row }">
              <el-progress :percentage="Math.round(row.cpu_percent)" :stroke-width="8" :color="row.cpu_percent > 80 ? '#ef4444' : (row.cpu_percent > 60 ? '#f59e0b' : '#3b82f6')" />
              <span style="font-size:10px;color:#94a3b8;margin-left:4px">{{ row.cpu_percent.toFixed(1) }}%</span>
            </template>
          </el-table-column>
          <el-table-column label="MEM" width="200">
            <template #default="{ row }">
              <el-progress :percentage="Math.round(row.mem_percent)" :stroke-width="8" :color="row.mem_percent > 90 ? '#ef4444' : (row.mem_percent > 70 ? '#f59e0b' : '#10b981')" />
              <span style="font-size:10px;color:#94a3b8;margin-left:4px">{{ row.mem_percent.toFixed(1) }}%</span>
            </template>
          </el-table-column>
          <el-table-column label="上行" width="90">
            <template #default="{ row }">
              <span style="font-family:ui-monospace,monospace;font-weight:700;color:#3b82f6">{{ row.up_bw_mbps.toFixed(0) }}</span>
              <span style="font-size:10px;color:#94a3b8"> Mbps</span>
            </template>
          </el-table-column>
          <el-table-column label="容量" width="180">
            <template #default="{ row }">
              <div class="rt-cap">
                <el-progress :percentage="row.capacity_total_mb > 0 ? Math.round((row.capacity_used_mb/row.capacity_total_mb)*100) : 0" :stroke-width="6" :show-text="false" :color="freeRatioColor(row.free_ratio)" />
                <span style="font-size:10px;font-family:ui-monospace,monospace">
                  <span :style="{color: freeRatioColor(row.free_ratio), fontWeight:700}">{{ (row.free_ratio * 100).toFixed(0) }}%</span>
                  <span style="color:#94a3b8"> free · {{ formatBytes(row.capacity_used_mb*1024*1024) }} / {{ formatBytes(row.capacity_total_mb*1024*1024) }}</span>
                </span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="在线率" width="80">
            <template #default="{ row }">
              <span style="font-family:ui-monospace,monospace;font-weight:700" :style="{color: row.online_rate >= 0.95 ? '#10b981' : (row.online_rate >= 0.8 ? '#f59e0b' : '#ef4444')}">
                {{ (row.online_rate * 100).toFixed(1) }}%
              </span>
            </template>
          </el-table-column>
          <el-table-column label="已分发" width="100">
            <template #default="{ row }">
              <span style="font-family:ui-monospace,monospace;color:#64748b">{{ formatBytes(row.served_bytes) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="标签">
            <template #default="{ row }">
              <span v-if="row.tags" style="font-size:10px;color:#94a3b8">{{ row.tags }}</span>
              <span v-else style="color:#cbd5e1">—</span>
            </template>
          </el-table-column>
        </el-table>
        <el-empty v-if="!filteredRealtime.length" description="暂无节点数据" />
      </el-card>
    </div>

    <div v-show="viewTab === 'list'">
    <el-row :gutter="14">
      <el-col :span="16">
        <el-card>
          <template #header>
            <div class="hdr">
              <strong>📡 节点列表（{{ store.nodes.length }}）</strong>
              <div>
                <el-button @click="store.refresh()">🔄 刷新</el-button>
                <el-button type="primary" @click="showDialog = true">+ 注册节点</el-button>
              </div>
            </div>
          </template>

          <el-table :data="store.nodes" stripe v-loading="store.loading" @row-click="openDetail" row-class-name="clickable">
            <el-table-column prop="name" label="名称" width="120">
              <template #default="{ row }">
                <span class="dot" :style="{ background: regionColor(row.region) }"></span>
                <strong>{{ row.name }}</strong>
              </template>
            </el-table-column>
            <el-table-column label="地域" width="90">
              <template #default="{ row }">
                <span :style="{ color: regionColor(row.region) }">{{ regionLabel(row.region) }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="isp" label="运营商" width="80" />
            <el-table-column label="状态" width="80">
              <template #default="{ row }">
                <el-tag :type="statusColor(row.status) as any" size="small">{{ row.status }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="健康度" width="260">
              <template #default="{ row }">
                <HealthCell :node="row" />
              </template>
            </el-table-column>
            <el-table-column label="容量" width="160">
              <template #default="{ row }">
                <el-progress :percentage="row.capacity_total_mb > 0 ? Math.round((row.capacity_used_mb / row.capacity_total_mb) * 100) : 0" :stroke-width="6" :show-text="false" />
                <span style="font-size:10px;color:#64748b">
                  {{ formatBytes(row.capacity_used_mb * 1024 * 1024) }} / {{ formatBytes(row.capacity_total_mb * 1024 * 1024) }}
                </span>
              </template>
            </el-table-column>
            <el-table-column label="CPU / Mem" width="120">
              <template #default="{ row }">
                <div style="display:flex;flex-direction:column;font-size:11px">
                  <span>CPU: {{ row.cpu_percent.toFixed(0) }}%</span>
                  <span>MEM: {{ row.mem_percent.toFixed(0) }}%</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="上行" width="80">
              <template #default="{ row }">{{ row.up_bw_mbps.toFixed(0) }}</template>
            </el-table-column>
            <el-table-column label="已分发" width="90">
              <template #default="{ row }">{{ formatBytes(row.served_bytes) }}</template>
            </el-table-column>
            <el-table-column label="在线率" width="70">
              <template #default="{ row }">{{ formatPercent(row.online_rate) }}</template>
            </el-table-column>
            <el-table-column label="操作" width="80" fixed="right">
              <template #default="{ row }">
                <el-button link size="small" @click.stop="openDetail(row)">详情</el-button>
                <el-button link size="small" type="danger" @click.stop="remove(row.id)">删</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>

      <el-col :span="8">
        <!-- 健康度全景 -->
        <el-card>
          <template #header>
            <div class="hdr">
              <strong>💚 集群健康度</strong>
              <el-tag size="small" :style="{ background: healthSummary.overallColor + '22', color: healthSummary.overallColor, borderColor: healthSummary.overallColor }">
                {{ healthSummary.overallLabel }}
              </el-tag>
            </div>
          </template>

          <!-- 集群总分 -->
          <div class="cluster-score">
            <svg width="120" height="120" viewBox="0 0 120 120">
              <circle cx="60" cy="60" r="52" fill="none" stroke="#f1f5f9" stroke-width="8" />
              <circle cx="60" cy="60" r="52" fill="none"
                :stroke="healthSummary.overallColor"
                stroke-width="8"
                :stroke-dasharray="326.7"
                :stroke-dashoffset="326.7 * (1 - healthSummary.avg / 100)"
                stroke-linecap="round"
                transform="rotate(-90 60 60)"
              />
              <text x="60" y="58" text-anchor="middle" font-size="32" font-weight="700" :fill="healthSummary.overallColor">
                {{ healthSummary.avg }}
              </text>
              <text x="60" y="78" text-anchor="middle" font-size="10" fill="#94a3b8" font-family="ui-monospace">
                AVG SCORE
              </text>
            </svg>
            <div class="cluster-meta">
              <div class="cluster-meta-row"><span>总节点</span><strong>{{ store.nodes.length }}</strong></div>
              <div class="cluster-meta-row"><span>在线率</span><strong>{{ Math.round(healthSummary.onlineRatio * 100) }}%</strong></div>
              <div class="cluster-meta-row"><span>告警数</span><strong :style="{ color: alertNodes.length > 0 ? '#ef4444' : '#10b981' }">{{ alertNodes.length }}</strong></div>
            </div>
          </div>

          <!-- 等级分布堆叠条 -->
          <div class="dist-title">等级分布</div>
          <div class="dist-bar">
            <div
              v-for="(b, key) in healthSummary.buckets"
              :key="key"
              class="dist-seg"
              :style="{ width: (b.count / healthSummary.total * 100) + '%', background: b.color }"
              :title="b.label + ': ' + b.count"
            ></div>
          </div>
          <div class="dist-legend">
            <div v-for="(b, key) in healthSummary.buckets" :key="key" class="dist-legend-item">
              <span class="dist-legend-dot" :style="{ background: b.color }"></span>
              <span>{{ b.label }}</span>
              <strong>{{ b.count }}</strong>
            </div>
          </div>

          <!-- 告警节点 -->
          <div v-if="alertNodes.length" class="alerts">
            <div class="alerts-title">⚠️ 告警节点 ({{ alertNodes.length }})</div>
            <div v-for="x in alertNodes.slice(0, 4)" :key="x.node.id" class="alert-row" @click="openDetail(x.node)">
              <span class="alert-dot" :style="{ background: x.health.levelColor }"></span>
              <span class="alert-name">{{ x.node.name }}</span>
              <span class="alert-score" :style="{ color: x.health.levelColor }">{{ x.health.score }}</span>
              <span v-if="!x.health.online" class="alert-tag">离线</span>
            </div>
          </div>
          <div v-else class="healthy-cluster">✅ 全部节点健康</div>
        </el-card>

        <el-card class="mt-14">
          <template #header><strong>🏆 性能排行</strong></template>
          <div class="rank-list">
            <div v-for="(n, i) in [...store.nodes].sort((a, b) => b.up_bw_mbps - a.up_bw_mbps).slice(0, 5)" :key="n.id" class="rank-row">
              <span class="rank-no">{{ i + 1 }}</span>
              <span class="rank-dot" :style="{ background: regionColor(n.region) }"></span>
              <span class="rank-name">{{ n.name }}</span>
              <span class="rank-val">{{ n.up_bw_mbps.toFixed(1) }} Mbps</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog v-model="showDialog" title="注册节点" width="500px">
      <el-form :model="form" label-width="120px">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="地域">
          <el-select v-model="form.region">
            <el-option label="华东" value="cn-east" />
            <el-option label="华北" value="cn-north" />
            <el-option label="华南" value="cn-south" />
            <el-option label="海外" value="global" />
          </el-select>
        </el-form-item>
        <el-form-item label="运营商">
          <el-select v-model="form.isp">
            <el-option label="电信" value="telecom" />
            <el-option label="联通" value="unicom" />
            <el-option label="移动" value="mobile" />
          </el-select>
        </el-form-item>
        <el-form-item label="容量(MB)"><el-input-number v-model="form.capacity_total_mb" :min="1024" /></el-form-item>
        <el-form-item label="标签"><el-input v-model="form.tags" placeholder="逗号分隔" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
        <el-button type="primary" @click="submit">注册</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="detailVisible" title="节点详情" size="540px" direction="rtl">
      <div v-if="detailNode" class="detail-pane">
        <div class="detail-header">
          <div class="d-name">{{ detailNode.name }}</div>
          <el-tag :type="statusColor(detailNode.status) as any">{{ detailNode.status }}</el-tag>
        </div>

        <HealthCell :node="detailNode" />

        <el-descriptions :column="2" border size="small" class="mt-14">
          <el-descriptions-item label="节点 ID">{{ detailNode.id }}</el-descriptions-item>
          <el-descriptions-item label="地域">
            <span :style="{ color: regionColor(detailNode.region) }">{{ regionLabel(detailNode.region) }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="运营商">{{ detailNode.isp }}</el-descriptions-item>
          <el-descriptions-item label="活跃任务">{{ detailNode.active_tasks }}</el-descriptions-item>
          <el-descriptions-item label="CPU">{{ detailNode.cpu_percent.toFixed(1) }}%</el-descriptions-item>
          <el-descriptions-item label="MEM">{{ detailNode.mem_percent.toFixed(1) }}%</el-descriptions-item>
          <el-descriptions-item label="上行带宽">{{ detailNode.up_bw_mbps.toFixed(2) }} Mbps</el-descriptions-item>
          <el-descriptions-item label="已分发">{{ formatBytes(detailNode.served_bytes) }}</el-descriptions-item>
          <el-descriptions-item label="容量">{{ formatBytes(detailNode.capacity_used_mb * 1024 * 1024) }} / {{ formatBytes(detailNode.capacity_total_mb * 1024 * 1024) }}</el-descriptions-item>
          <el-descriptions-item label="在线率">{{ formatPercent(detailNode.online_rate) }}</el-descriptions-item>
          <el-descriptions-item label="最后心跳" :span="2">{{ formatTime(detailNode.last_heartbeat_at) }}</el-descriptions-item>
        </el-descriptions>

        <h4 class="mt-14">📋 任务分配流</h4>
        <!-- mini 统计 -->
        <div class="assign-stats">
          <div class="as-item">
            <div class="as-val">{{ detailStats.total }}</div>
            <div class="as-lbl">分配总数</div>
          </div>
          <div class="as-item">
            <div class="as-val" style="color:#3b82f6">{{ detailStats.active }}</div>
            <div class="as-lbl">活跃中</div>
          </div>
          <div class="as-item">
            <div class="as-val" style="color:#10b981">{{ detailStats.succeeded }}</div>
            <div class="as-lbl">已完成</div>
          </div>
          <div class="as-item">
            <div class="as-val" style="color:#ef4444">{{ detailStats.failed }}</div>
            <div class="as-lbl">失败</div>
          </div>
          <div class="as-item">
            <div class="as-val">{{ detailStats.success_rate.toFixed(1) }}%</div>
            <div class="as-lbl">成功率</div>
          </div>
          <div class="as-item">
            <div class="as-val">{{ detailStats.avg_duration_ms > 0 ? (detailStats.avg_duration_ms/1000).toFixed(1)+'s' : '—' }}</div>
            <div class="as-lbl">平均耗时</div>
          </div>
          <div class="as-item">
            <div class="as-val">{{ detailStats.avg_throughput_mbps > 0 ? detailStats.avg_throughput_mbps.toFixed(1)+'Mbps' : '—' }}</div>
            <div class="as-lbl">平均吞吐</div>
          </div>
        </div>
        <!-- 过滤 -->
        <div class="assign-filter">
          <el-select v-model="assignFilter" size="small" style="width:130px" @change="loadDetail">
            <el-option label="全部状态" value="all" />
            <el-option label="active (活跃)" value="active" />
            <el-option label="assigned" value="assigned" />
            <el-option label="pulling" value="pulling" />
            <el-option label="caching" value="caching" />
            <el-option label="serving" value="serving" />
            <el-option label="done" value="done" />
            <el-option label="failed" value="failed" />
          </el-select>
          <span class="hint">{{ filteredAssignments.length }} 条</span>
          <el-button size="small" type="primary" :loading="seeding" @click="seedAssignments">⚡ 注入历史</el-button>
        </div>
        <el-table :data="filteredAssignments.slice(0, 30)" size="small" max-height="280" @row-click="openAsgnEvents">
          <el-table-column prop="id" label="Asgn ID" width="140">
            <template #default="{ row }">
              <span class="mono clickable">{{ row.id.slice(0, 16) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="租户" width="100">
            <template #default="{ row }">
              <el-tag size="small" :type="row.tenant_name ? 'success' : 'info'" effect="plain">{{ row.tenant_name || '—' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-tag size="small" :type="asgnStatusType(row.status) as any">
                {{ row.status }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="进度" width="120">
            <template #default="{ row }">
              <el-progress :percentage="row.progress" :stroke-width="6" :show-text="true" />
            </template>
          </el-table-column>
          <el-table-column label="吞吐" width="80">
            <template #default="{ row }">
              <span style="font-family:ui-monospace,monospace;font-size:11px">{{ row.throughput_mbps > 0 ? row.throughput_mbps.toFixed(1)+'Mbps' : '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="耗时" width="80">
            <template #default="{ row }">
              <span style="font-family:ui-monospace,monospace;font-size:11px">{{ row.duration_ms > 0 ? (row.duration_ms/1000).toFixed(1)+'s' : '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="失败原因">
            <template #default="{ row }">
              <span v-if="row.failure_reason" style="color:#ef4444;font-size:11px">{{ row.failure_reason }}</span>
              <span v-else style="color:#94a3b8;font-size:11px">—</span>
            </template>
          </el-table-column>
        </el-table>
        <el-empty v-if="!loadingDetail && filteredAssignments.length === 0" description="该节点暂无任务" />
      </div>
    </el-drawer>

    <!-- ===== 单分配事件流 dialog ===== -->
    <el-dialog v-model="eventsVisible" :title="'分配事件链 · ' + eventsAsgnId" width="620px">
      <div v-loading="eventsLoading">
        <div class="ev-flow">
          <div v-for="(e, i) in asgnEvents" :key="e.id" class="ev-step" :class="'ev-' + e.event_type">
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
            <div v-if="i < asgnEvents.length - 1" class="ev-line"></div>
          </div>
          <div v-if="!asgnEvents.length && !eventsLoading" class="empty">
            <el-empty description="暂无事件" />
          </div>
        </div>
      </div>
    </el-dialog>
    </div>
  </div>
</template>

<style scoped>
.hdr { display: flex; justify-content: space-between; align-items: center; }
.mt-14 { margin-top: 14px; }
.dot { display:inline-block; width:8px; height:8px; border-radius:50%; margin-right:6px; vertical-align: middle; }
:deep(.clickable) { cursor: pointer; }
:deep(.clickable:hover > td) { background: #eff6ff !important; }

/* === 健康度全景 === */
.cluster-score { display: flex; gap: 18px; align-items: center; margin-bottom: 14px; }
.cluster-meta { flex: 1; display: flex; flex-direction: column; gap: 6px; }
.cluster-meta-row { display: flex; justify-content: space-between; font-size: 12px; padding: 4px 8px; background: #f8fafc; border-radius: 4px; }
.cluster-meta-row span { color: #64748b; }

.dist-title { font-size: 12px; font-weight: 700; color: #64748b; margin-bottom: 6px; }
.dist-bar { display: flex; height: 10px; border-radius: 5px; overflow: hidden; background: #f1f5f9; margin-bottom: 8px; }
.dist-seg { height: 100%; transition: width 0.4s ease; min-width: 0; }
.dist-legend { display: grid; grid-template-columns: 1fr 1fr; gap: 4px; font-size: 11px; }
.dist-legend-item { display: flex; align-items: center; gap: 4px; padding: 2px 4px; }
.dist-legend-item strong { margin-left: auto; font-family: ui-monospace, monospace; }
.dist-legend-dot { width: 8px; height: 8px; border-radius: 50%; }

.alerts { margin-top: 12px; padding-top: 10px; border-top: 1px dashed #fecaca; }
.alerts-title { font-size: 12px; font-weight: 700; color: #ef4444; margin-bottom: 6px; }
.alert-row { display: grid; grid-template-columns: 8px 1fr auto auto; align-items: center; gap: 6px; padding: 4px 6px; font-size: 11px; border-radius: 3px; cursor: pointer; }
.alert-row:hover { background: #fef2f2; }
.alert-dot { width: 8px; height: 8px; border-radius: 50%; }
.alert-name { font-weight: 600; }
.alert-score { font-family: ui-monospace, monospace; font-weight: 700; }
.alert-tag { font-size: 10px; padding: 1px 5px; background: #94a3b8; color: #fff; border-radius: 8px; }
.healthy-cluster { margin-top: 12px; padding: 12px; text-align: center; background: #ecfdf5; color: #10b981; font-weight: 700; border-radius: 6px; font-size: 12px; }

.rank-list { display: flex; flex-direction: column; gap: 6px; }
.rank-row { display: grid; grid-template-columns: 24px 12px 1fr auto; align-items: center; gap: 6px; padding: 4px 8px; border-radius: 4px; background: #f8fafc; }
.rank-no { font-family: ui-monospace, monospace; font-weight: 700; color: #94a3b8; }
.rank-dot { width: 8px; height: 8px; border-radius: 50%; }
.rank-name { font-size: 12px; }
.rank-val { font-family: ui-monospace, monospace; font-weight: 600; color: #0f172a; font-size: 12px; }
.detail-pane { padding: 0 8px; }
.detail-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 14px; }
.d-name { font-size: 20px; font-weight: 700; }
.mono { font-family: ui-monospace, monospace; font-size: 11px; }


/* === 节点详情：任务分配流 === */
.assign-stats {
  display: grid; grid-template-columns: repeat(7, 1fr);
  gap: 4px; margin-bottom: 10px;
  background: #f8fafc; padding: 8px; border-radius: 6px;
}
.assign-stats .as-item { text-align: center; padding: 4px 2px; }
.assign-stats .as-val { font-size: 16px; font-weight: 700; font-family: ui-monospace, monospace; color: #0f172a; }
.assign-stats .as-lbl { font-size: 10px; color: #94a3b8; margin-top: 1px; }
.assign-filter {
  display: flex; gap: 8px; align-items: center; margin-bottom: 8px;
}
.assign-filter .hint { color: #94a3b8; font-size: 11px; }

/* === 事件流时间轴 === */
.ev-flow { padding: 0 4px; }
.ev-step {
  position: relative; padding: 6px 0 14px 28px; min-height: 50px;
}
.ev-dot {
  position: absolute; left: 8px; top: 10px;
  width: 12px; height: 12px; border-radius: 50%;
  background: #cbd5e1; border: 2px solid #fff;
  box-shadow: 0 0 0 2px #cbd5e1;
}
.ev-line {
  position: absolute; left: 13px; top: 22px; bottom: 0;
  width: 2px; background: #e2e8f0;
}
.ev-assigned .ev-dot { background: #94a3b8; box-shadow: 0 0 0 2px #94a3b8; }
.ev-pulling .ev-dot { background: #f59e0b; box-shadow: 0 0 0 2px #f59e0b; }
.ev-caching .ev-dot { background: #f59e0b; box-shadow: 0 0 0 2px #f59e0b; }
.ev-serving .ev-dot { background: #3b82f6; box-shadow: 0 0 0 2px #3b82f6; }
.ev-done .ev-dot { background: #10b981; box-shadow: 0 0 0 2px #10b981; }
.ev-failed .ev-dot { background: #ef4444; box-shadow: 0 0 0 2px #ef4444; }
.ev-content { background: #f8fafc; padding: 8px 10px; border-radius: 4px; border-left: 3px solid #cbd5e1; }
.ev-header { display: flex; gap: 8px; align-items: center; margin-bottom: 4px; }
.ev-time { font-family: ui-monospace, monospace; font-size: 11px; color: #64748b; }
.ev-progress { font-family: ui-monospace, monospace; font-size: 11px; color: #0f172a; font-weight: 700; }
.ev-meta { display: flex; gap: 10px; font-size: 11px; color: #475569; font-family: ui-monospace, monospace; }

/* === drawer row click === */
:deep(.el-table__row) { cursor: pointer; }



/* === 节点页 tabs === */
.nodes-tabs { margin-bottom: 12px; }
.nodes-tabs :deep(.el-tabs__nav-wrap::after) { background: #e2e8f0; }

/* === 实时节点 KPI === */
.mb-12 { margin-bottom: 12px; }
.rt-kpi { background: linear-gradient(135deg, #f8fafc 0%, #f1f5f9 100%); border: 1px solid #e2e8f0; border-radius: 6px; padding: 10px 6px; text-align: center; }
.rt-kpi.total { background: linear-gradient(135deg, #dbeafe 0%, #bfdbfe 100%); border-color: #3b82f6; }
.rtk-val { font-size: 18px; font-weight: 800; font-family: ui-monospace, monospace; color: #0f172a; }
.rt-kpi.total .rtk-val { color: #2563eb; }
.rtk-lbl { font-size: 10px; color: #94a3b8; margin-top: 2px; }

/* === 实时节点过滤 === */
.rt-filter { display: flex; gap: 8px; align-items: center; }

/* === 容量单元格 === */
.rt-cap { display: flex; flex-direction: column; gap: 2px; }

</style>

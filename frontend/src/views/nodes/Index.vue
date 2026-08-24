<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useNodesStore } from '@/stores/nodes'
import { REGION_COLORS, REGION_NAMES } from '@/utils/earth'
import { formatBytes, formatPercent, formatTime, statusColor } from '@/utils/format'
import HealthCell from '@/components/HealthCell.vue'
import { evalHealth } from '@/utils/health'

const store = useNodesStore()
const showDialog = ref(false)
const detailNode = ref<any>(null)
const detailAssignments = ref<any[]>([])
const loadingDetail = ref(false)

const form = ref({
  name: '',
  region: 'cn-east',
  isp: 'telecom',
  capacity_total_mb: 4096,
  tags: ''
})

onMounted(() => store.refresh())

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

async function openDetail(node: any) {
  detailNode.value = node
  loadingDetail.value = true
  try {
    const r = await fetch('/api/v1/nodes/' + node.id, { headers: { 'X-PCDN-Token': 'admin-demo-token' } })
    const j = await r.json()
    if (j.code === 0) {
      detailAssignments.value = j.data.assignments || []
    }
  } catch (e) { /* ignore */ }
  loadingDetail.value = false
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

    <el-drawer v-model="detailNode" title="节点详情" size="540px" direction="rtl">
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
        <el-table :data="detailAssignments.slice(0, 30)" size="small" max-height="320">
          <el-table-column prop="id" label="Asgn ID" width="155">
            <template #default="{ row }">
              <span class="mono">{{ row.id.slice(0, 18) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="{ row }">
              <el-tag size="small" :type="({
                assigned: 'info', pulling: 'warning', caching: 'warning',
                serving: 'primary', done: 'success', failed: 'danger'
              }[row.status] || 'info') as any">
                {{ row.status }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="progress" label="进度" width="100">
            <template #default="{ row }">
              <el-progress :percentage="row.progress" :stroke-width="6" :show-text="false" />
            </template>
          </el-table-column>
          <el-table-column prop="reported_bytes" label="已上报">
            <template #default="{ row }">
              {{ formatBytes(row.reported_bytes) }}
            </template>
          </el-table-column>
        </el-table>
        <el-empty v-if="!loadingDetail && detailAssignments.length === 0" description="该节点暂无任务" />
      </div>
    </el-drawer>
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
</style>

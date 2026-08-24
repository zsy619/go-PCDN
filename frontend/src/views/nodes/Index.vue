<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useNodesStore } from '@/stores/nodes'
import { REGION_COLORS, REGION_NAMES } from '@/utils/earth'
import { formatBytes, formatPercent, formatTime, statusColor } from '@/utils/format'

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

function healthScore(n: any): number {
  if (!n) return 0
  let s = 100
  if (n.status !== 'online') return 0
  s -= n.cpu_percent * 0.4
  s -= n.mem_percent * 0.3
  s -= Math.min(30, n.active_tasks * 2)
  return Math.max(0, Math.round(s))
}
function healthColor(s: number): string {
  if (s >= 80) return '#10b981'
  if (s >= 60) return '#3b82f6'
  if (s >= 40) return '#f59e0b'
  return '#ef4444'
}
function healthLabel(s: number): string {
  if (s >= 80) return '🟢 优秀'
  if (s >= 60) return '🔵 良好'
  if (s >= 40) return '🟡 一般'
  return '🔴 告警'
}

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
            <el-table-column label="健康度" width="100">
              <template #default="{ row }">
                <span :style="{ color: healthColor(healthScore(row)), fontWeight: 700 }">
                  {{ healthScore(row) }}
                </span>
                <span style="font-size:10px;color:#94a3b8;margin-left:4px">{{ healthLabel(healthScore(row)).slice(2) }}</span>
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
        <el-card>
          <template #header><strong>📊 集群总览</strong></template>
          <div class="stats">
            <div class="stat-item">
              <div class="stat-val">{{ store.nodes.length }}</div>
              <div class="stat-lbl">总节点</div>
            </div>
            <div class="stat-item">
              <div class="stat-val" style="color:#10b981">
                {{ store.nodes.filter(n => n.status === 'online').length }}
              </div>
              <div class="stat-lbl">在线</div>
            </div>
            <div class="stat-item">
              <div class="stat-val" style="color:#f59e0b">
                {{ store.nodes.filter(n => n.active_tasks > 0).length }}
              </div>
              <div class="stat-lbl">有任务</div>
            </div>
            <div class="stat-item">
              <div class="stat-val">
                {{ Math.round(store.nodes.reduce((s, n) => s + n.cpu_percent, 0) / Math.max(1, store.nodes.length)) }}%
              </div>
              <div class="stat-lbl">平均 CPU</div>
            </div>
          </div>
          <div class="cap-bar">
            <div class="cap-bar-title">集群容量</div>
            <el-progress
              :percentage="Math.round(
                store.nodes.reduce((s, n) => s + n.capacity_used_mb, 0) /
                Math.max(1, store.nodes.reduce((s, n) => s + n.capacity_total_mb, 0)) * 100
              )"
              :stroke-width="10"
            />
            <div style="font-size:11px;color:#64748b;margin-top:4px">
              已用 {{ formatBytes(store.nodes.reduce((s, n) => s + n.capacity_used_mb, 0) * 1024 * 1024) }} /
              总 {{ formatBytes(store.nodes.reduce((s, n) => s + n.capacity_total_mb, 0) * 1024 * 1024) }}
            </div>
          </div>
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

        <div class="health-box" :style="{ background: 'linear-gradient(135deg,' + healthColor(healthScore(detailNode)) + '22,' + healthColor(healthScore(detailNode)) + '11)' }">
          <div class="health-num" :style="{ color: healthColor(healthScore(detailNode)) }">
            {{ healthScore(detailNode) }}
          </div>
          <div class="health-tag">{{ healthLabel(healthScore(detailNode)) }}</div>
        </div>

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
.stats { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.stat-item { background: #f8fafc; border-radius: 6px; padding: 12px; text-align: center; }
.stat-val { font-size: 22px; font-weight: 700; font-family: ui-monospace, monospace; color: #0f172a; }
.stat-lbl { font-size: 11px; color: #64748b; margin-top: 2px; }
.cap-bar { margin-top: 14px; }
.cap-bar-title { font-size: 12px; color: #64748b; margin-bottom: 6px; }
.rank-list { display: flex; flex-direction: column; gap: 6px; }
.rank-row { display: grid; grid-template-columns: 24px 12px 1fr auto; align-items: center; gap: 6px; padding: 4px 8px; border-radius: 4px; background: #f8fafc; }
.rank-no { font-family: ui-monospace, monospace; font-weight: 700; color: #94a3b8; }
.rank-dot { width: 8px; height: 8px; border-radius: 50%; }
.rank-name { font-size: 12px; }
.rank-val { font-family: ui-monospace, monospace; font-weight: 600; color: #0f172a; font-size: 12px; }
.detail-pane { padding: 0 8px; }
.detail-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 14px; }
.d-name { font-size: 20px; font-weight: 700; }
.health-box { padding: 24px; text-align: center; border-radius: 8px; }
.health-num { font-size: 56px; font-weight: 800; font-family: ui-monospace, monospace; line-height: 1; }
.health-tag { margin-top: 4px; font-size: 14px; }
.mono { font-family: ui-monospace, monospace; font-size: 11px; }
</style>

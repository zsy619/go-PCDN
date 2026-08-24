<template>
  <div class="scheduling-page">
    <div class="header">
      <div>
        <h2>🎯 调度智能 · M2</h2>
        <p class="subtitle">实时调度决策 / 节点评分雷达 / 智能监控 / 持久化历史</p>
      </div>
      <div class="header-right">
        <el-tag type="success" effect="dark" round>● {{ agents.length }} NODES</el-tag>
        <el-tag type="warning" effect="dark" round>⚡ {{ decisions.length }} RECENT</el-tag>
        <el-tag type="primary" effect="dark" round>📦 {{ stats.total_decisions }} TOTAL</el-tag>
        <el-button size="small" type="primary" :loading="loading" @click="refreshAll">🔄 刷新</el-button>
      </div>
    </div>

    <!-- ===== 聚合统计条 ===== -->
    <el-row :gutter="14" class="mb-14">
      <el-col :span="6"><div class="stat-card">
        <div class="s-icon">📊</div>
        <div class="s-val">{{ stats.total_decisions }}</div>
        <div class="s-lbl">决策总数</div>
      </div></el-col>
      <el-col :span="6"><div class="stat-card">
        <div class="s-icon">🎯</div>
        <div class="s-val">{{ stats.avg_top_score.toFixed(2) }}</div>
        <div class="s-lbl">平均 Top Score</div>
      </div></el-col>
      <el-col :span="6"><div class="stat-card">
        <div class="s-icon">⚡</div>
        <div class="s-val">{{ stats.avg_picked_count.toFixed(1) }}</div>
        <div class="s-lbl">平均选中数</div>
      </div></el-col>
      <el-col :span="6"><div class="stat-card">
        <div class="s-icon">⏱</div>
        <div class="s-val">{{ stats.avg_duration_ms.toFixed(1) }}ms</div>
        <div class="s-lbl">平均调度耗时</div>
      </div></el-col>
    </el-row>

    <el-row :gutter="14">
      <el-col :span="14">
        <!-- ===== 节点评分雷达 ===== -->
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>📊 节点评分雷达（M2 实时打分）</span>
              <span class="hint">基于最近一次决策的 5 维评分</span>
            </div>
          </template>
          <div class="radar-grid">
            <div v-for="a in agents" :key="a.name" class="radar-cell">
              <NodeRadar :agent="a" :score="scoreOf(a.name)" :picked="isPicked(a.name)" />
            </div>
          </div>
        </el-card>

        <!-- ===== 调度决策时间线 ===== -->
        <el-card shadow="hover" class="mt-14">
          <template #header>
            <div class="card-header">
              <span>📜 调度决策时间线</span>
              <div class="filter-row">
                <el-select v-model="filterRegion" placeholder="地域" clearable size="small" style="width:100px">
                  <el-option label="全部" value="" />
                  <el-option v-for="r in REGIONS" :key="r" :label="regionLabel(r)" :value="r" />
                </el-select>
                <el-select v-model="filterStatus" placeholder="状态" clearable size="small" style="width:90px">
                  <el-option label="全部" value="" />
                  <el-option label="仅成功" value="picked" />
                  <el-option label="仅失败" value="missed" />
                </el-select>
                <el-input v-model="filterText" placeholder="任务ID" clearable size="small" style="width:140px" />
                <span class="hint">{{ filteredDecisions.length }} / {{ decisions.length }}</span>
              </div>
            </div>
          </template>

          <!-- 虚拟时间轴 -->
          <div class="timeline">
            <div v-for="(d, i) in filteredDecisions" :key="d.id || (d.task_id + i)" class="timeline-item">
              <!-- 左：时间轴竖线 + 节点圆点 -->
              <div class="tl-rail">
                <div class="tl-dot" :class="dotClass(d)">
                  <span class="tl-dot-inner">{{ (i + 1).toString().padStart(2, '0') }}</span>
                </div>
                <div v-if="i < filteredDecisions.length - 1" class="tl-line"></div>
              </div>

              <!-- 右：决策卡 -->
              <div class="tl-card" @click="openDecision(d)">
                <div class="tl-card-header">
                  <div class="tl-time">
                    <span class="time-h">{{ formatHM(d.created_at || d.at) }}</span>
                    <span class="time-s">{{ formatS(d.created_at || d.at) }}</span>
                  </div>
                  <div class="tl-region">
                    <el-tag size="small" :type="regionTagType(d.pref_region)" effect="plain">
                      {{ regionLabel(d.pref_region) }}
                    </el-tag>
                  </div>
                  <div class="tl-task">
                    <span class="tid">{{ (d.task_id || '').slice(0, 18) }}</span>
                    <span class="url" :title="d.url">{{ shortUrl(d.url) }}</span>
                  </div>
                  <div class="tl-stats">
                    <span class="tl-stat"><b>{{ d.candidates || (d.picks.length + d.skipped.length) }}</b> 候选</span>
                    <span class="tl-stat picked"><b>{{ d.picked_count || d.picks.length }}</b> 选中</span>
                    <span class="tl-stat score"><b>{{ (d.top_score || (d.picks[0]?.total || 0)).toFixed(2) }}</b> Top</span>
                  </div>
                  <div class="tl-arrow">→</div>
                </div>

                <!-- 选中 + 跳过节点 chip 流（带原因） -->
                <div class="chips">
                  <div v-for="p in (d.picks || [])" :key="'p-' + p.node_id" class="chip picked">
                    <span class="chip-name">{{ p.node_name || p.node_id }}</span>
                    <span class="chip-score">{{ (p.score || p.total || 0).toFixed(2) }}</span>
                    <span class="chip-reason">✓ {{ p.reason || '高分命中' }}</span>
                  </div>
                  <div v-for="p in (d.skipped || []).slice(0, 4)" :key="'s-' + p.node_id" class="chip skipped" :title="p.reason">
                    <span class="chip-name">{{ p.node_name || p.node_id }}</span>
                    <span class="chip-score">{{ (p.score || p.total || 0).toFixed(2) }}</span>
                    <span class="chip-reason">× {{ p.reason || '分数排名靠后' }}</span>
                  </div>
                  <div v-if="(d.skipped || []).length > 4" class="chip-more">
                    +{{ (d.skipped || []).length - 4 }} more
                  </div>
                </div>
              </div>
            </div>
            <div v-if="!filteredDecisions.length" class="empty">
              <el-empty description="暂无符合过滤条件的调度决策" />
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="10">
        <!-- ===== 节点命中榜 ===== -->
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>🏆 节点命中榜（Top 10）</span>
              <span class="hint">最近 200 次决策</span>
            </div>
          </template>
          <div class="rank-table">
            <div v-for="(n, i) in stats.top_picked_nodes" :key="n.node_id" class="rank-row">
              <span class="rk-no">{{ i + 1 }}</span>
              <span class="rk-region" :style="{ background: regionColor(n.region) }"></span>
              <span class="rk-name">{{ n.node_name }}</span>
              <div class="rk-bar">
                <div class="rk-fill" :style="{ width: barWidth(n.pick_count) + '%' }"></div>
              </div>
              <span class="rk-count"><b>{{ n.pick_count }}</b></span>
              <span class="rk-score">avg {{ n.avg_score.toFixed(2) }}</span>
            </div>
          </div>
        </el-card>

        <!-- ===== 地域分布 ===== -->
        <el-card shadow="hover" class="mt-14">
          <template #header>
            <div class="card-header">
              <span>🌍 决策地域分布</span>
              <span class="hint">按 pref_region 统计</span>
            </div>
          </template>
          <div class="region-bar">
            <div v-for="(cnt, r) in stats.by_region" :key="r" class="region-seg" :style="{ width: (cnt / stats.total_decisions * 100) + '%', background: regionColor(r) }" :title="regionLabel(r) + ': ' + cnt"></div>
          </div>
          <div class="region-legend">
            <div v-for="(cnt, r) in stats.by_region" :key="r" class="rl-item">
              <span class="rl-dot" :style="{ background: regionColor(r) }"></span>
              <span>{{ regionLabel(r) }}</span>
              <strong>{{ cnt }}</strong>
            </div>
          </div>
        </el-card>

        <!-- ===== 算法说明 ===== -->
        <el-card shadow="hover" class="mt-14">
          <template #header>
            <div class="card-header"><span>🧠 算法说明</span></div>
          </template>
          <div class="formula">
            <div class="formula-line"><code>score = 2·sameRegion + 3·freeRatio + 1·onlineRate − 2·load + 0.5·(bw/100)</code></div>
            <ul class="legend-list">
              <li><b style="color:#10b981">+2.0</b> 同地域命中</li>
              <li><b style="color:#3b82f6">+3.0</b> × 节点空闲率</li>
              <li><b style="color:#6366f1">+1.0</b> × 在线率</li>
              <li><b style="color:#f59e0b">−2.0</b> × 负载</li>
              <li><b style="color:#8b5cf6">+0.5</b> × 上行带宽/100 Mbps</li>
            </ul>
          </div>
        </el-card>

        <!-- ===== 待调度任务 ===== -->
        <el-card shadow="hover" class="mt-14">
          <template #header>
            <div class="card-header">
              <span>📦 待调度任务</span>
              <span class="hint">{{ activeTasks.length }} 进行中</span>
            </div>
          </template>
          <div class="task-list">
            <div v-for="t in activeTasks.slice(0, 8)" :key="t.id" class="task-row">
              <el-tag :type="statusType(t.status) as any" size="small">{{ statusLabel(t.status) }}</el-tag>
              <span class="t-url">{{ shortUrl(t.url) }}</span>
              <el-tag size="small" :type="regionTagType(t.pref_region) as any" effect="plain">{{ regionLabel(t.pref_region) }}</el-tag>
              <span class="muted">prio {{ t.priority }}</span>
            </div>
            <div v-if="!activeTasks.length" class="muted" style="text-align:center;padding:14px">暂无任务</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- ===== 决策详情抽屉 ===== -->
    <el-drawer v-model="detailVisible" :title="'决策详情 #' + (detail?.id || '')" size="540px" direction="rtl">
      <div v-if="detail" class="d-detail">
        <div class="dd-row">
          <span class="dd-lbl">任务 ID</span><code>{{ detail.task_id }}</code>
        </div>
        <div class="dd-row">
          <span class="dd-lbl">URL</span><code style="word-break:break-all">{{ detail.url }}</code>
        </div>
        <div class="dd-row">
          <span class="dd-lbl">地域</span>
          <el-tag :type="regionTagType(detail.pref_region) as any" size="small">{{ regionLabel(detail.pref_region) }}</el-tag>
        </div>
        <div class="dd-row">
          <span class="dd-lbl">时间</span><code>{{ new Date(detail.created_at).toLocaleString() }}</code>
        </div>
        <div class="dd-row">
          <span class="dd-lbl">候选 / 选中</span>
          <strong>{{ detail.candidates }} / {{ detail.picked_count }}</strong>
        </div>
        <div class="dd-row">
          <span class="dd-lbl">Top / Avg Score</span>
          <strong>{{ detail.top_score.toFixed(3) }} / {{ detail.avg_score.toFixed(3) }}</strong>
        </div>
        <div class="dd-row" v-if="detail.duration_ms">
          <span class="dd-lbl">调度耗时</span><strong>{{ detail.duration_ms }}ms</strong>
        </div>

        <div class="dd-section">
          <div class="dd-title">✅ 选中节点（{{ detail.picks?.length || 0 }}）</div>
          <div v-for="p in detail.picks" :key="'dp-' + p.node_id" class="dd-node picked">
            <div class="ddn-h">
              <strong>{{ p.node_name }}</strong>
              <span class="ddn-region" :style="{ background: regionColor(p.region) }"></span>
              <code>{{ p.region }}</code>
              <span class="ddn-score">{{ p.score.toFixed(2) }}</span>
            </div>
            <div class="ddn-sub">
              <span>空闲率 {{ (p.free_ratio * 100).toFixed(0) }}%</span>
              <span>在线率 {{ (p.online_rate * 100).toFixed(0) }}%</span>
              <span>带宽 {{ p.up_bandwidth.toFixed(1) }} Mbps</span>
              <span v-if="p.same_region" class="ddn-hit">同地域</span>
            </div>
            <div class="ddn-reason">{{ p.reason }}</div>
          </div>
        </div>

        <div class="dd-section" v-if="detail.skipped?.length">
          <div class="dd-title">⊘ 跳过节点（{{ detail.skipped.length }}）</div>
          <div v-for="p in detail.skipped" :key="'ds-' + p.node_id" class="dd-node skipped">
            <div class="ddn-h">
              <strong>{{ p.node_name }}</strong>
              <span class="ddn-region" :style="{ background: regionColor(p.region) }"></span>
              <code>{{ p.region }}</code>
              <span class="ddn-score">{{ p.score.toFixed(2) }}</span>
            </div>
            <div class="ddn-sub">
              <span>空闲率 {{ (p.free_ratio * 100).toFixed(0) }}%</span>
              <span>在线率 {{ (p.online_rate * 100).toFixed(0) }}%</span>
              <span>带宽 {{ p.up_bandwidth.toFixed(1) }} Mbps</span>
              <span v-if="p.same_region" class="ddn-hit">同地域</span>
            </div>
            <div class="ddn-reason skip-reason">× {{ p.reason }}</div>
          </div>
        </div>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { AgentsApi } from '@/api/agents'
import { DecisionsApi } from '@/api/decisions'
import NodeRadar from '@/components/NodeRadar.vue'
import { REGION_NAMES, REGION_COLORS } from '@/utils/earth'

const agents = ref<any[]>([])
const decisions = ref<any[]>([])            // 内存最近 50
const persistentDecisions = ref<any[]>([])  // DB 历史（分页）
const overview = ref<any>({})
const activeTasks = ref<any[]>([])
const loading = ref(false)
const detailVisible = ref(false)
const detail = ref<any>(null)

const stats = ref({
  total_decisions: 0,
  avg_top_score: 0,
  avg_picked_count: 0,
  avg_candidates: 0,
  avg_duration_ms: 0,
  by_region: {} as Record<string, number>,
  top_picked_nodes: [] as any[],
  recent_hour: 0,
})

const REGIONS = ['cn-east', 'cn-south', 'cn-north', 'global']
const filterRegion = ref('')
const filterStatus = ref('')
const filterText = ref('')

let agentsTimer: number | undefined
let decisionsTimer: number | undefined
let statsTimer: number | undefined

function scoreOf(name: string) {
  for (let i = decisions.value.length - 1; i >= 0; i--) {
    const d = decisions.value[i]
    for (const p of d.picks || []) {
      if (p.node_name === name) return p.total || p.score || 0
    }
    for (const p of d.skipped || []) {
      if (p.node_name === name) return p.total || p.score || 0
    }
  }
  return 0
}

function isPicked(name: string) {
  for (let i = decisions.value.length - 1; i >= 0; i--) {
    const d = decisions.value[i]
    for (const p of d.picks || []) {
      if (p.node_name === name) return true
    }
    return false
  }
  return false
}

function shortUrl(u: string) {
  if (!u) return ''
  try {
    const url = new URL(u)
    return url.pathname.length > 1 ? url.pathname : url.hostname
  } catch {
    return u.length > 30 ? u.slice(0, 30) + '…' : u
  }
}

function regionLabel(r: string) { return REGION_NAMES[r] || r }
function regionColor(r: string) {
  const c = REGION_COLORS[r] ?? REGION_COLORS.unknown
  return '#' + c.toString(16).padStart(6, '0')
}

function regionTagType(r: string): 'success' | 'warning' | 'primary' | 'info' {
  if (r === 'cn-east') return 'success'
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

function statusLabel(s: string) {
  return { pending: '待处理', dispatching: '调度中', running: '运行中', succeeded: '已完成', failed: '失败' }[s] || s
}

function formatHM(t: string | Date) {
  const d = typeof t === 'string' ? new Date(t) : t
  const h = d.getHours().toString().padStart(2, '0')
  const m = d.getMinutes().toString().padStart(2, '0')
  return h + ':' + m
}
function formatS(t: string | Date) {
  const d = typeof t === 'string' ? new Date(t) : t
  const s = d.getSeconds().toString().padStart(2, '0')
  return ':' + s
}
function formatTime(t: string | Date) {
  const d = typeof t === 'string' ? new Date(t) : t
  return d.toLocaleString('zh-CN', { hour12: false })
}

function dotClass(d: any) {
  const picked = (d.picked_count || d.picks?.length || 0) > 0
  const candidates = d.candidates || (d.picks?.length || 0) + (d.skipped?.length || 0)
  if (!picked) return 'tl-dot-miss'
  if (candidates <= 2) return 'tl-dot-scarce'
  if (candidates <= 5) return 'tl-dot-mid'
  return 'tl-dot-rich'
}

function barWidth(n: number) {
  const max = stats.value.top_picked_nodes[0]?.pick_count || 1
  return Math.round((n / max) * 100)
}

// 过滤
const filteredDecisions = computed(() => {
  let list = decisions.value.slice().reverse()
  if (filterRegion.value) list = list.filter(d => d.pref_region === filterRegion.value)
  if (filterText.value) list = list.filter(d => (d.task_id || '').includes(filterText.value))
  if (filterStatus.value === 'picked') list = list.filter(d => (d.picked_count || d.picks?.length || 0) > 0)
  if (filterStatus.value === 'missed') list = list.filter(d => (d.picked_count || d.picks?.length || 0) === 0)
  return list
})

async function openDecision(d: any) {
  detailVisible.value = true
  if (d.id) {
    try {
      const r = await fetch('/api/v1/decisions/' + d.id, { headers: { 'X-PCDN-Token': 'admin-demo-token' } })
      const j = await r.json()
      if (j.code === 0) detail.value = j.data
      else detail.value = d
    } catch { detail.value = d }
  } else {
    detail.value = d
  }
}

async function refreshAll() {
  loading.value = true
  try {
    const [list, decs, ov, tasks, s, pd] = await Promise.all([
      AgentsApi.all(),
      DecisionsApi.recent(),
      fetch('/api/v1/stats/overview', { headers: { 'X-PCDN-Token': 'admin-demo-token' } }).then(r => r.json()).then(j => j.data),
      fetch('/api/v1/tasks', { headers: { 'X-PCDN-Token': 'admin-demo-token' } }).then(r => r.json()).then(j => j.data),
      fetch('/api/v1/decisions/stats', { headers: { 'X-PCDN-Token': 'admin-demo-token' } }).then(r => r.json()).then(j => j.data),
      fetch('/api/v1/decisions?limit=100', { headers: { 'X-PCDN-Token': 'admin-demo-token' } }).then(r => r.json()).then(j => j.data),
    ])
    agents.value = list
    decisions.value = decs
    overview.value = ov
    activeTasks.value = tasks.filter((t: any) => t.status === 'pending' || t.status === 'dispatching' || t.status === 'running')
    stats.value = s || stats.value
    persistentDecisions.value = pd?.list || []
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
  statsTimer = window.setInterval(() => {
    fetch('/api/v1/decisions/stats', { headers: { 'X-PCDN-Token': 'admin-demo-token' } })
      .then(r => r.json()).then(j => stats.value = j.data || stats.value)
  }, 3000)
})
onBeforeUnmount(() => {
  if (agentsTimer) clearInterval(agentsTimer)
  if (decisionsTimer) clearInterval(decisionsTimer)
  if (statsTimer) clearInterval(statsTimer)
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
.mb-14 { margin-bottom: 14px; }

.stat-card {
  background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%);
  color: #f8fafc; border-radius: 8px; padding: 12px 14px;
  display: flex; gap: 12px; align-items: center;
}
.s-icon { font-size: 28px; }
.s-val { font-size: 24px; font-weight: 800; font-family: ui-monospace, monospace; color: #10b981; }
.s-lbl { font-size: 11px; color: #94a3b8; }

.radar-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 12px; }
.radar-cell { background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%); border-radius: 8px; padding: 8px; }

.formula { padding: 8px 0; }
.formula-line { background: #0f172a; color: #10b981; padding: 12px; border-radius: 6px; font-family: ui-monospace, monospace; font-size: 12px; margin-bottom: 12px; overflow-x: auto; }
.legend-list { list-style: none; padding: 0; margin: 0; font-size: 12px; line-height: 1.8; }

.filter-row { display: flex; gap: 6px; align-items: center; }

/* === 时间线 === */
.timeline { padding: 8px 4px; max-height: 720px; overflow-y: auto; }
.timeline-item { display: grid; grid-template-columns: 32px 1fr; gap: 12px; margin-bottom: 14px; }

.tl-rail { position: relative; display: flex; flex-direction: column; align-items: center; }
.tl-dot {
  width: 28px; height: 28px; border-radius: 50%;
  display: flex; align-items: center; justify-content: center;
  font-size: 10px; font-weight: 700; color: #fff;
  box-shadow: 0 0 0 4px #fff;
  z-index: 1;
}
.tl-dot-inner { font-family: ui-monospace, monospace; }
.tl-dot-rich { background: linear-gradient(135deg, #10b981, #34d399); }
.tl-dot-mid { background: linear-gradient(135deg, #f59e0b, #fbbf24); }
.tl-dot-scarce { background: linear-gradient(135deg, #ef4444, #f87171); }
.tl-dot-miss { background: linear-gradient(135deg, #94a3b8, #cbd5e1); }
.tl-line {
  width: 2px; flex: 1; min-height: 20px;
  background: repeating-linear-gradient(to bottom, #cbd5e1 0, #cbd5e1 4px, transparent 4px, transparent 8px);
  margin-top: 4px;
}

.tl-card {
  background: #fff; border: 1px solid #e2e8f0;
  border-radius: 8px; padding: 10px 12px;
  cursor: pointer; transition: all 0.15s;
}
.tl-card:hover { border-color: #3b82f6; box-shadow: 0 4px 12px rgba(59,130,246,0.1); transform: translateX(2px); }

.tl-card-header { display: grid; grid-template-columns: 70px 80px 1fr auto 16px; gap: 10px; align-items: center; }
.tl-time { display: flex; flex-direction: column; line-height: 1.1; }
.time-h { font-family: ui-monospace, monospace; font-weight: 700; font-size: 13px; color: #0f172a; }
.time-s { font-family: ui-monospace, monospace; font-size: 10px; color: #94a3b8; }
.tl-task { display: flex; flex-direction: column; line-height: 1.2; min-width: 0; }
.tid { font-family: ui-monospace, monospace; font-size: 10px; color: #94a3b8; }
.url { font-size: 12px; color: #0f172a; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tl-stats { display: flex; gap: 8px; font-size: 11px; color: #64748b; }
.tl-stat { font-family: ui-monospace, monospace; }
.tl-stat b { color: #0f172a; }
.tl-stat.picked b { color: #10b981; }
.tl-stat.score b { color: #3b82f6; }
.tl-arrow { color: #94a3b8; font-size: 16px; font-weight: 700; }

.chips { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 8px; }
.chip {
  display: inline-flex; align-items: center; gap: 4px;
  padding: 2px 8px; border-radius: 12px;
  font-size: 10px; font-family: ui-monospace, monospace;
  border: 1px solid;
}
.chip.picked { background: #dcfce7; color: #166534; border-color: #86efac; }
.chip.skipped { background: #f1f5f9; color: #475569; border-color: #cbd5e1; opacity: 0.85; }
.chip-name { font-weight: 700; }
.chip-score { font-weight: 800; }
.chip-reason { font-style: italic; opacity: 0.85; }
.chip-more { font-size: 10px; color: #64748b; padding: 2px 6px; align-self: center; }

/* === 命中榜 === */
.rank-table { display: flex; flex-direction: column; gap: 6px; }
.rank-row { display: grid; grid-template-columns: 24px 10px 1fr 80px 50px 60px; gap: 8px; align-items: center; padding: 4px 6px; border-radius: 4px; background: #f8fafc; }
.rk-no { font-family: ui-monospace, monospace; font-weight: 700; color: #94a3b8; font-size: 11px; text-align: center; }
.rk-region { width: 10px; height: 10px; border-radius: 50%; }
.rk-name { font-size: 12px; font-weight: 600; }
.rk-bar { height: 8px; background: #f1f5f9; border-radius: 4px; overflow: hidden; }
.rk-fill { height: 100%; background: linear-gradient(90deg, #10b981, #34d399); transition: width 0.4s; }
.rk-count { font-family: ui-monospace, monospace; font-weight: 800; font-size: 13px; color: #0f172a; text-align: right; }
.rk-score { font-family: ui-monospace, monospace; font-size: 10px; color: #94a3b8; }

/* === 地域分布 === */
.region-bar { display: flex; height: 14px; border-radius: 7px; overflow: hidden; background: #f1f5f9; margin-bottom: 8px; }
.region-seg { height: 100%; transition: width 0.4s; min-width: 0; }
.region-legend { display: grid; grid-template-columns: 1fr 1fr; gap: 4px; font-size: 11px; }
.rl-item { display: flex; align-items: center; gap: 4px; padding: 2px 4px; }
.rl-item strong { margin-left: auto; font-family: ui-monospace, monospace; }
.rl-dot { width: 8px; height: 8px; border-radius: 50%; }

/* === 待调度任务 === */
.task-list { display: flex; flex-direction: column; gap: 4px; }
.task-row { display: flex; gap: 6px; align-items: center; padding: 4px 6px; border-radius: 4px; background: #f8fafc; font-size: 12px; }
.t-url { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-family: ui-monospace, monospace; font-size: 11px; }

.empty { padding: 40px; }

/* === 决策详情抽屉 === */
.d-detail { padding: 0 12px; }
.dd-row { display: grid; grid-template-columns: 110px 1fr; gap: 10px; padding: 6px 0; border-bottom: 1px dashed #e2e8f0; font-size: 13px; }
.dd-row code { font-family: ui-monospace, monospace; font-size: 12px; color: #3b82f6; }
.dd-lbl { color: #64748b; }
.dd-section { margin-top: 16px; }
.dd-title { font-weight: 700; font-size: 13px; margin-bottom: 8px; color: #0f172a; }
.dd-node { background: #f8fafc; border-radius: 6px; padding: 8px 10px; margin-bottom: 6px; border-left: 3px solid; }
.dd-node.picked { border-color: #10b981; }
.dd-node.skipped { border-color: #94a3b8; opacity: 0.85; }
.ddn-h { display: flex; align-items: center; gap: 8px; font-size: 12px; }
.ddn-region { width: 8px; height: 8px; border-radius: 50%; }
.ddn-h code { font-family: ui-monospace, monospace; font-size: 10px; color: #64748b; }
.ddn-score { margin-left: auto; font-family: ui-monospace, monospace; font-weight: 800; font-size: 14px; color: #0f172a; }
.ddn-sub { display: flex; gap: 8px; font-size: 10px; color: #64748b; margin-top: 4px; }
.ddn-hit { color: #10b981; font-weight: 700; }
.ddn-reason { font-size: 11px; color: #16a34a; margin-top: 4px; font-style: italic; }
.skip-reason { color: #94a3b8; }

.mono { font-family: ui-monospace, monospace; font-size: 11px; }
.muted { color: #94a3b8; font-size: 10px; margin-left: 6px; }
</style>


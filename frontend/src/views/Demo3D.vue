<template>
  <div class="demo-page">
    <div class="header">
      <div class="header-left">
        <h2>🌐 边缘计算 3D 演示</h2>
        <p class="subtitle">Three.js · 5 个真实运行节点 · 实时调度闭环</p>
      </div>
      <div class="header-right">
        <el-tag type="success" effect="dark" round>
          ● {{ agents.length }} NODES ONLINE
        </el-tag>
        <el-button-group>
          <el-button size="small" @click="resetView">⟲ 重置视角</el-button>
          <el-dropdown @command="seedTasks" :show-timeout="50" trigger="click">
            <el-button size="small" type="warning" plain :loading="seeding">
              🌱 注入测试数据 ▾
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="20">20 条（轻量演示）</el-dropdown-item>
                <el-dropdown-item command="50">50 条（中等压力）</el-dropdown-item>
                <el-dropdown-item command="100">100 条（推荐）</el-dropdown-item>
                <el-dropdown-item command="200">200 条（高负载）</el-dropdown-item>
                <el-dropdown-item command="500" divided>500 条（压测）</el-dropdown-item>
                <el-dropdown-item command="1000">1000 条（巨型压测）</el-dropdown-item>
                <el-dropdown-item command="2000">2000 条（极限）</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
          <el-button size="small" type="primary" @click="autoDemo" :loading="autoDemoing">
            🎬 自动演示 (8 场景)
          </el-button>
        </el-button-group>
        <el-radio-group v-model="viewPreset" size="small" @change="applyViewPreset">
          <el-radio-button value="globe">🌐 全球</el-radio-button>
          <el-radio-button value="china">🇨🇳 中国</el-radio-button>
          <el-radio-button value="follow">🎯 跟随</el-radio-button>
        </el-radio-group>
      </div>
    </div>

    <el-steps :active="step" finish-status="success" class="steps" align-center>
      <el-step title="① 节点上线" description="5 个 agent 注册" />
      <el-step title="② 提交任务" description="POST /api/v1/tasks" />
      <el-step title="③ 调度选节点" description="按地域/负载/带宽打分" />
      <el-step title="④ 任务执行" description="agent pull → cache → serve" />
      <el-step title="⑤ 完成上报" description="stats 实时刷新" />
    </el-steps>

    <div class="layout">
      <div class="col-left">
        <el-card shadow="hover" class="card agent-card">
          <template #header>
            <div class="card-header">
              <span>📡 实时节点</span>
              <el-tag size="small" type="success">{{ agents.length }} 在线</el-tag>
            </div>
          </template>
          <div class="agent-list">
            <div
              v-for="a in agents"
              :key="a.name"
              class="agent-row"
              :class="{ active: activeNodeName === a.name }"
              @click="setActive(a.name)"
            >
              <div class="dot" :style="{ background: regionColor(a.region) }"></div>
              <div class="info">
                <div class="name">
                  <span class="n-text">{{ a.name }}</span>
                  <span class="region">{{ regionName(a.region) }}/{{ a.isp }}</span>
                </div>
                <div class="metrics">
                  <div class="m-row">
                    <span class="m-label">CPU</span>
                    <el-progress :percentage="Math.round(a.cpu_percent)" :stroke-width="4" :color="cpuColor(a.cpu_percent)" :show-text="false" />
                    <span class="m-val">{{ a.cpu_percent.toFixed(0) }}%</span>
                  </div>
                  <div class="m-row">
                    <span class="m-label">MEM</span>
                    <el-progress :percentage="Math.round(a.mem_percent)" :stroke-width="4" :color="memColor(a.mem_percent)" :show-text="false" />
                    <span class="m-val">{{ a.mem_percent.toFixed(0) }}%</span>
                  </div>
                  <div class="bw">
                    ↑ {{ a.up_bw_mbps.toFixed(1) }} Mbps
                    · served {{ (a.served_bytes/1024/1024).toFixed(1) }} MB
                  </div>
                </div>
              </div>
            </div>
            <el-empty v-if="!agents.length" description="暂无节点" :image-size="60" />
          </div>
        </el-card>

        <el-card shadow="hover" class="card overview-card">
          <template #header><span>📊 全局概览</span></template>
          <div class="overview-grid">
            <div class="ov-item">
              <div class="ov-val">{{ overview.online_nodes || 0 }}</div>
              <div class="ov-lbl">在线节点</div>
            </div>
            <div class="ov-item">
              <div class="ov-val">{{ overview.total_nodes || 0 }}</div>
              <div class="ov-lbl">总节点</div>
            </div>
            <div class="ov-item highlight">
              <div class="ov-val">{{ overview.active_tasks || 0 }}</div>
              <div class="ov-lbl">活跃任务</div>
            </div>
            <div class="ov-item">
              <div class="ov-val">{{ overview.total_tasks || 0 }}</div>
              <div class="ov-lbl">累计任务</div>
            </div>
            <div class="ov-item wide">
              <div class="ov-val">{{ formatBytes(overview.served_bytes_total || 0) }}</div>
              <div class="ov-lbl">累计流量</div>
            </div>
            <div class="ov-item">
              <div class="ov-val">{{ (overview.up_bw_avg_mbps || 0).toFixed(0) }}</div>
              <div class="ov-lbl">平均上行 Mbps</div>
            </div>
          </div>
        </el-card>
      </div>

      <div class="col-center">
        <div class="scene-wrapper">
          <ThreeScene ref="sceneRef" :agents="displayAgents" :active-node-name="activeNodeName" @pick="setActive" />
          <!-- 实时仪表幅层 -->
          <div class="hud">
            <div class="hud-row"><span class="hd-lbl">🚀 飞行粒子</span><span class="hd-val">{{ flyingFlights }}</span></div>
            <div class="hud-row"><span class="hd-lbl">⚡ 调度延迟</span><span class="hd-val">{{ scheduleLatency }} ms</span></div>
            <div class="hud-row"><span class="hd-lbl">📊 渲染 FPS</span><span class="hd-val">{{ fps }}</span></div>
            <div class="hud-row"><span class="hd-lbl">🌍 当前视角</span><span class="hd-val">{{ viewLabel }}</span></div>
          </div>
          <div class="legend-panel">
            <div class="legend-title">REGIONS</div>
            <div v-for="(c, r) in REGION_COLORS" :key="r" class="lg-row">
              <span class="dot" :style="{ background: '#' + c.toString(16).padStart(6, '0'), boxShadow: '0 0 6px #' + c.toString(16).padStart(6, '0') }"></span>
              <span class="lg-name">{{ REGION_NAMES[r] || r }}</span>
            </div>
            <div class="legend-title" style="margin-top: 12px;">CONTROL</div>
            <div class="ctrl-row">
              <span class="dot" style="background: #fbbf24; box-shadow: 0 0 6px #fbbf24"></span>
              <span class="lg-name">调度中心 (北京)</span>
            </div>
          </div>
        </div>
      </div>

      <div class="col-right">
        <el-card shadow="hover" class="card">
          <template #header>
            <div class="card-header">
              <span>🚀 任务下发</span>
            </div>
          </template>
          <el-form label-width="78px" size="small" class="task-form">
            <el-form-item label="URL">
              <el-input v-model="taskForm.url" placeholder="https://..." clearable />
            </el-form-item>
            <div class="form-row-2">
              <el-form-item label="大小MB">
                <el-input-number v-model="taskForm.sizeMB" :min="1" :max="100" size="small" />
              </el-form-item>
              <el-form-item label="副本数">
                <el-input-number v-model="taskForm.replicas" :min="1" :max="5" size="small" />
              </el-form-item>
            </div>
            <el-form-item label="偏好地域">
              <el-select v-model="taskForm.prefRegion" size="small" style="width:100%">
                <el-option label="不限" value="" />
                <el-option label="华东" value="cn-east" />
                <el-option label="华北" value="cn-north" />
                <el-option label="华南" value="cn-south" />
                <el-option label="海外" value="global" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="submitTask" :loading="submitting" style="width:100%">
                ⚡ 下发任务
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>

        <el-card shadow="hover" class="card log-card">
          <template #header>
            <div class="card-header">
              <span>📜 调度日志</span>
              <el-button size="small" text @click="logs = []">清空</el-button>
            </div>
          </template>
          <div class="log-list">
            <div v-for="(l, i) in logs" :key="i" class="log-item" :class="l.type">
              <span class="ts">{{ l.ts }}</span>
              <span class="msg">{{ l.msg }}</span>
            </div>
            <div v-if="!logs.length" class="empty">点击「自动演示」或「下发任务」开始</div>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { ElMessage } from 'element-plus'
import { AgentsApi } from '@/api/agents'
import type { Metrics } from '@/types/agent'
import { REGION_COLORS, REGION_NAMES } from '@/utils/earth'
import ThreeScene from '@/components/ThreeScene.vue'

const agents = ref<Metrics[]>([])
// 5 个测试节点固定顺序：node-1, node-2, node-3, node-4, node-5
// 缺的会被过滤，保证地球显示顺序稳定
const DEFAULT_ORDER = ['node-1', 'node-2', 'node-3', 'node-4', 'node-5']
const displayAgents = computed(() => {
  const byName = new Map(agents.value.map(a => [a.name, a]))
  const ordered: Metrics[] = []
  for (const n of DEFAULT_ORDER) {
    const a = byName.get(n)
    if (a) ordered.push(a)
  }
  // 追加非默认节点（防御性）
  for (const a of agents.value) {
    if (!DEFAULT_ORDER.includes(a.name)) ordered.push(a)
  }
  return ordered
})
const overview = ref<any>({})
const sceneRef = ref<any>(null)
const seenDecisionIds = new Set<string>()
const activeNodeName = ref<string | null>(null)
const step = ref(0)
const submitting = ref(false)
const autoDemoing = ref(false)
const seeding = ref(false)
const logs = ref<{ ts: string; msg: string; type: string }[]>([])
const viewPreset = ref<'globe' | 'china' | 'follow'>('china')
const flyingFlights = ref(0)
const scheduleLatency = ref(0)
const fps = ref(60)
const viewLabel = computed(() => ({ globe: '🌐 全球', china: '🇨🇳 中国', follow: '🎯 跟随' }[viewPreset.value]))
let flightCounter = 0
let fpsTimer: number | undefined
let flightCleanTimer: number | undefined

function applyViewPreset() {
  if (!sceneRef.value) return
  if (viewPreset.value === 'follow') {
    if (activeNodeName.value) sceneRef.value.setFollowNode(activeNodeName.value)
    else { viewPreset.value = 'china'; sceneRef.value.flyToPreset('china') }
  } else {
    sceneRef.value.flyToPreset(viewPreset.value)
  }
  pushLog('view → ' + viewLabel.value, 'info')
}
function spawnFlight(toName: string, kind: 'dispatch' | 'report' | 'retry' = 'dispatch') {
  if (!sceneRef.value) return
  const colors = { dispatch: 0x60a5fa, report: 0x10b981, retry: 0xef4444 }
  sceneRef.value.scheduleFlightFromScheduler(toName, colors[kind], kind)
  flyingFlights.value++
  flightCounter++
  const t0 = performance.now()
  setTimeout(() => {
    scheduleLatency.value = Math.round(performance.now() - t0)
    setTimeout(() => flyingFlights.value = Math.max(0, flyingFlights.value - 1), 1200)
  }, 1100)
}
function pulseNode(name: string, intensity: number) {
  if (!sceneRef.value) return
  sceneRef.value.setTrafficPulse(name, intensity)
}

const taskForm = ref({
  url: 'https://www.example.com/largefile.mp4',
  sizeMB: 5,
  replicas: 2,
  prefRegion: 'cn-east'
})

function now() {
  const d = new Date()
  return d.toTimeString().slice(0, 8)
}
function pushLog(msg: string, type = 'info') {
  logs.value.unshift({ ts: now(), msg, type })
  if (logs.value.length > 80) logs.value.pop()
}
function regionColor(r: string) {
  return '#' + (REGION_COLORS[r] ?? REGION_COLORS.unknown).toString(16).padStart(6, '0')
}
function regionName(r: string) { return REGION_NAMES[r] || r }
function cpuColor(v: number) {
  if (v < 60) return '#67c23a'
  if (v < 85) return '#e6a23c'
  return '#f56c6c'
}
function memColor(v: number) {
  if (v < 70) return '#67c23a'
  if (v < 90) return '#e6a23c'
  return '#f56c6c'
}
function formatBytes(n: number) {
  if (n < 1024) return n + ' B'
  if (n < 1024 * 1024) return (n / 1024).toFixed(2) + ' KB'
  if (n < 1024 * 1024 * 1024) return (n / 1024 / 1024).toFixed(2) + ' MB'
  return (n / 1024 / 1024 / 1024).toFixed(2) + ' GB'
}

function setActive(name: string) {
  activeNodeName.value = activeNodeName.value === name ? null : name
  if (activeNodeName.value) {
    pushLog('highlight node: ' + name, 'pick')
    // 自动定位到该节点经纬度（同时支持 3D 节点点击与左侧列表点击）
    const a = agents.value.find(x => x.name === name)
    if (a && sceneRef.value) {
      // 用户手动点选 → 直接飞向该节点（覆盖 auto-fit 状态）
      const sc = sceneRef.value as any
      if (typeof sc.flyToNode === 'function') sc.flyToNode(name)
      else if (typeof sc.flyToLatLng === 'function') sc.flyToLatLng(a.lat, a.lng, 4.5)
    }
    if (viewPreset.value === 'follow') sceneRef.value?.setFollowNode(name)
    // 流量脉冲反馈
    if (a) pulseNode(name, a.cpu_percent)
  }
}

function resetView() {
  activeNodeName.value = null
  pushLog('view reset', 'info')
}

async function seedTasks(countStr: string | number) {
  const count = Number(countStr) || 100
  if (seeding.value) return
  seeding.value = true
  pushLog('seeding ' + count + ' test tasks...', 'info')
  step.value = 1
  try {
    const token = localStorage.getItem('pcdn-admin-token') || 'admin-demo-token'
    const resp = await fetch('/api/v1/admin/seed-tasks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-PCDN-Token': token },
      body: JSON.stringify({ count })
    })
    const j = await resp.json()
    if (j.code !== 0) throw new Error(j.msg)
    const created = j.data.created
    pushLog('✓ seeded ' + created + ' tasks, scheduler dispatching...', 'success')
    ElMessage.success('已注入 ' + created + ' 条测试任务')
    fetchOverview()
    step.value = 2
  } catch (e: any) {
    pushLog('seed failed: ' + e.message, 'error')
    ElMessage.error(e.message)
  } finally {
    seeding.value = false
  }
}

async function submitTask() {
  if (submitting.value) return
  submitting.value = true
  step.value = 1
  pushLog('submit ' + taskForm.value.url + ' ' + taskForm.value.sizeMB + 'MB x' + taskForm.value.replicas + ' pref=' + (taskForm.value.prefRegion || 'any'))
  try {
    const token = localStorage.getItem('pcdn-admin-token') || 'admin-demo-token'
    const resp = await fetch('/api/v1/tasks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-PCDN-Token': token },
      body: JSON.stringify({
        url: taskForm.value.url,
        bytes: taskForm.value.sizeMB * 1024 * 1024,
        priority: 5,
        pref_region: taskForm.value.prefRegion || undefined,
        replicas: taskForm.value.replicas
      })
    })
    const j = await resp.json()
    if (j.code !== 0) throw new Error(j.msg)
    const taskId = j.data.id
    step.value = 2
    pushLog('task created id=' + taskId.slice(0, 18) + ' status=' + j.data.status, 'success')
    await watchTask(taskId)
    // 任务完成后回程上报动画
    if (activeNodeName.value) {
      spawnFlight(activeNodeName.value, 'report')
      // 流量脉冲
      const a = agents.value.find(x => x.name === activeNodeName.value)
      pulseNode(activeNodeName.value, a ? Math.min(100, a.cpu_percent + 10) : 60)
    }
  } catch (e: any) {
    pushLog('failed: ' + e.message, 'error')
    ElMessage.error(e.message)
  } finally {
    submitting.value = false
  }
}

async function watchTask(taskId: string) {
  const token = localStorage.getItem('pcdn-admin-token') || 'admin-demo-token'
  for (let i = 0; i < 20; i++) {
    await new Promise(r => setTimeout(r, 1000))
    const r = await fetch('/api/v1/tasks/' + taskId, { headers: { 'X-PCDN-Token': token } })
    const j = await r.json()
    const t = j.data && j.data.task
    const asg = j.data && j.data.assignments && j.data.assignments[0]
    if (asg) {
      const nodeName = agents.value.find(a => a.node_id === asg.node_id)?.name
      if (nodeName) {
        activeNodeName.value = nodeName
        step.value = 3
        if (i === 0) {
          pushLog('dispatcher picked ' + nodeName + ' asgn=' + asg.id.slice(0, 18), 'schedule')
          // 🛩️ 调度中心 → 节点 飞行动画
          spawnFlight(nodeName, 'dispatch')
        }
      }
    }
    if (t && t.status === 'succeeded') {
      step.value = 5
      pushLog('done assigned=' + t.total_assigned + ' succ=' + t.total_succeeded + ' fail=' + t.total_failed, 'success')
      return
    }
    if (t && t.status === 'failed') { pushLog('failed', 'error'); return }
  }
  pushLog('timeout', 'warn')
}

async function autoDemo() {
  if (autoDemoing.value) return
  autoDemoing.value = true
  const cases = [
    { url: 'https://cdn.example.com/east.mp4',  sizeMB: 4,  replicas: 1, prefRegion: 'cn-east',  label: '华东短视频 4MB',     kind: 'dispatch' as const },
    { url: 'https://cdn.example.com/north.mp4', sizeMB: 8,  replicas: 2, prefRegion: 'cn-north', label: '华北直播 8MB×2',      kind: 'dispatch' as const },
    { url: 'https://cdn.example.com/south.mp4', sizeMB: 3,  replicas: 1, prefRegion: 'cn-south', label: '华南图床 3MB',         kind: 'dispatch' as const },
    { url: 'https://cdn.example.com/global.mp4',sizeMB: 6,  replicas: 2, prefRegion: 'global',   label: '海外节点 6MB',         kind: 'dispatch' as const },
    { url: 'https://cdn.example.com/big.zip',   sizeMB: 12, replicas: 3, prefRegion: '',         label: '大文件 多副本',        kind: 'dispatch' as const },
    { url: 'https://cdn.example.com/retry.flv', sizeMB: 5,  replicas: 2, prefRegion: 'cn-east',  label: '重试场景',             kind: 'retry' as const },
    { url: 'https://cdn.example.com/sync.mp4',  sizeMB: 7,  replicas: 2, prefRegion: 'cn-north', label: '多副本同步',           kind: 'dispatch' as const },
    { url: 'https://cdn.example.com/final.apk', sizeMB: 9,  replicas: 1, prefRegion: 'cn-south', label: '完成上报',             kind: 'report' as const }
  ]
  step.value = 1
  pushLog('🎬 auto demo start, ' + cases.length + ' scenarios', 'info')
  for (let i = 0; i < cases.length; i++) {
    const c = cases[i]
    pushLog('[' + (i+1) + '/' + cases.length + '] ' + c.label + ' ' + c.sizeMB + 'MB x' + c.replicas + ' pref=' + (c.prefRegion || 'any'))
    const old = Object.assign({}, taskForm.value)
    taskForm.value = { url: c.url, sizeMB: c.sizeMB, replicas: c.replicas, prefRegion: c.prefRegion }
    await submitTask()
    taskForm.value = old
    // 演示完成后上报动画
    if (c.kind === 'report' && activeNodeName.value) spawnFlight(activeNodeName.value, 'report')
    await new Promise(r => setTimeout(r, 1500))
  }
  step.value = 5
  pushLog('🎬 auto demo done', 'success')
  autoDemoing.value = false
}

async function fetchOverview() {
  const token = localStorage.getItem('pcdn-admin-token') || 'admin-demo-token'
  try {
    const r = await fetch('/api/v1/stats/overview', { headers: { 'X-PCDN-Token': token } })
    const j = await r.json()
    if (j.code === 0) overview.value = j.data
  } catch {}
}

let agentsTimer: number | undefined
let overviewTimer: number | undefined
let decisionsTimer: number | undefined

// 监听调度决策 → 触发 3D 网络脉冲动画
async function pollDecisions() {
  try {
    const r = await fetch('/api/v1/stats/decisions', { headers: { 'X-PCDN-Token': 'admin-demo-token' } })
    const j = await r.json()
    const list = (j.data || []) as any[]
    for (const d of list) {
      // 用 task_id + at 去重
      const key = d.task_id + '|' + d.at
      if (seenDecisionIds.has(key)) continue
      seenDecisionIds.add(key)
      // 限制 cache 大小防止内存泄漏
      if (seenDecisionIds.size > 500) {
        const arr = Array.from(seenDecisionIds)
        seenDecisionIds = new Set(arr.slice(arr.length - 200))
      }
      // 触发动画：调度中心飞线 + 同/异地区分
      if (sceneRef.value && d.picks && d.picks.length > 0) {
        for (const p of d.picks) {
          const color = p.same_region_hit ? 0x10b981 : 0xfbbf24
          try {
            sceneRef.value.animateNetworkPulse(p.node_name, p.node_name, color)
            // 调度中心 → 节点 飞行粒子（仅首次见到）
            if (i < 3 && d.picks.length <= 3) {
              const kind = p.same_region_hit ? 'dispatch' : 'retry'
              spawnFlight(p.node_name, kind)
            }
            // 流量脉冲
            const a = agents.value.find(x => x.name === p.node_name)
            if (a) pulseNode(p.node_name, a.cpu_percent)
          } catch(e){}
        }
      }
    }
  } catch (e) { /* ignore */ }
}

onMounted(() => {
  pushLog('init: pull metrics from 5 agents')
let autoFitDone = false
  function flyToAgentsCenter() {
    if (!sceneRef.value) return
    const list = agents.value
    if (list.length === 0) return
    // 球面平均：用单位向量求和 → 取经纬
    let sx = 0, sy = 0, sz = 0
    for (const a of list) {
      const lat = (a.lat * Math.PI) / 180
      const lng = (a.lng * Math.PI) / 180
      sx += Math.cos(lat) * Math.cos(lng)
      sy += Math.cos(lat) * Math.sin(lng)
      sz += Math.sin(lat)
    }
    sx /= list.length; sy /= list.length; sz /= list.length
    const cLat = (Math.asin(sz) * 180) / Math.PI
    const cLng = (Math.atan2(sy, sx) * 180) / Math.PI
    // 视野半径 = 节点最大球面距离 → 决定相机距离
    let maxAng = 0
    for (const a of list) {
      const dLat = (a.lat - cLat) * Math.PI / 180
      const dLng = (a.lng - cLng) * Math.PI / 180
      const ang = Math.sqrt(dLat * dLat + dLng * dLng * Math.cos(cLat * Math.PI / 180) ** 2)
      if (ang > maxAng) maxAng = ang
    }
    const dist = Math.max(4, Math.min(11, 4 + maxAng * 4))
    if (sceneRef.value && (sceneRef.value as any).flyToLatLng) {
      ;(sceneRef.value as any).flyToLatLng(cLat, cLng, dist)
      console.log('[AUTO-FIT] flyToLatLng lat=' + cLat.toFixed(2) + ' lng=' + cLng.toFixed(2) + ' dist=' + dist.toFixed(2) + ' nodes=' + list.length)
    }
    pushLog('auto-fit → (' + cLat.toFixed(1) + ',' + cLng.toFixed(1) + ') dist=' + dist.toFixed(1) + ' covers ' + list.length + ' nodes', 'info')
  }
  AgentsApi.all().then(list => {
    agents.value = list
    pushLog('connected ' + list.length + ' nodes', 'success')
    if (!autoFitDone && list.length > 0) {
      autoFitDone = true
      let tries = 0
      const waitReady = window.setInterval(function() {
        tries++
        const sc = sceneRef.value
        if (sc && sc.flyToLatLng) {
          window.clearInterval(waitReady)
          flyToAgentsCenter()
        }
        if (tries > 30) window.clearInterval(waitReady)
      }, 100)
    }
  })
  agentsTimer = window.setInterval(() => {
    AgentsApi.all().then(list => { agents.value = list })
  }, 3000)
  fetchOverview()
  overviewTimer = window.setInterval(fetchOverview, 3000)
  // 每 2s 轮询决策 → 触发 3D 网络脉冲
  pollDecisions()
  decisionsTimer = window.setInterval(pollDecisions, 2000)
  // FPS 采样
  let lastT = performance.now(), frames = 0
  fpsTimer = window.setInterval(() => {
    const now = performance.now()
    const fpsVal = Math.round(frames / ((now - lastT) / 1000))
    fps.value = fpsVal
    frames = 0; lastT = now
  }, 1000)
  function fpsCount() { frames++; requestAnimationFrame(fpsCount) }
  fpsCount()
  // 初始视图
  setTimeout(() => applyViewPreset(), 600)
})
onBeforeUnmount(() => {
  if (agentsTimer) clearInterval(agentsTimer)
  if (overviewTimer) clearInterval(overviewTimer)
  if (decisionsTimer) clearInterval(decisionsTimer)
  if (fpsTimer) clearInterval(fpsTimer)
})
</script>

<style scoped>
.demo-page { padding: 16px; min-height: calc(100vh - 80px); display: flex; flex-direction: column; gap: 14px; }
.header { display: flex; justify-content: space-between; align-items: flex-end; gap: 12px; }
.header h2 { margin: 0 0 4px 0; font-size: 22px; }
.header .subtitle { margin: 0; color: #64748b; font-size: 12px; }
.header-right { display: flex; gap: 8px; align-items: center; }
.steps { padding: 8px 12px; background: #fff; border-radius: 8px; }
.layout { display: grid; grid-template-columns: 320px 1fr 320px; gap: 14px; flex: 1; min-height: 0; }
.col-left, .col-right { display: flex; flex-direction: column; gap: 14px; min-height: 0; }
.col-center { display: flex; flex-direction: column; min-height: 0; }
.card { display: flex; flex-direction: column; }
.card :deep(.el-card__body) { flex: 1; min-height: 0; overflow: hidden; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.agent-list { display: flex; flex-direction: column; gap: 6px; max-height: 360px; overflow-y: auto; }
.agent-row {
  display: flex; align-items: flex-start; gap: 8px; padding: 8px;
  border: 1px solid #e2e8f0; border-radius: 6px; cursor: pointer;
  transition: all 0.2s; background: #fff;
}
.agent-row:hover { background: #f8fafc; transform: translateY(-1px); }
.agent-row.active {
  background: linear-gradient(135deg, #eff6ff 0%, #dbeafe 100%);
  border-color: #3b82f6;
  box-shadow: 0 2px 8px rgba(59, 130, 246, 0.15);
}
.agent-row .dot { width: 10px; height: 10px; border-radius: 50%; flex-shrink: 0; margin-top: 4px; box-shadow: 0 0 6px currentColor; }
.agent-row .info { flex: 1; min-width: 0; }
.agent-row .name { display: flex; justify-content: space-between; font-weight: 600; font-size: 12px; color: #0f172a; }
.agent-row .region { color: #94a3b8; font-weight: normal; font-size: 10px; }
.agent-row .metrics { margin-top: 4px; }
.agent-row .m-row { display: flex; align-items: center; gap: 6px; margin-bottom: 2px; }
.agent-row .m-label { font-size: 10px; color: #64748b; width: 28px; flex-shrink: 0; }
.agent-row .m-val { font-size: 10px; color: #475569; width: 32px; text-align: right; flex-shrink: 0; }
.agent-row :deep(.el-progress) { flex: 1; }
.agent-row .bw { font-size: 10px; color: #64748b; margin-top: 2px; }
.overview-card { padding: 0; }
.overview-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
.ov-item {
  background: linear-gradient(135deg, #f8fafc 0%, #f1f5f9 100%);
  border: 1px solid #e2e8f0; border-radius: 6px;
  padding: 10px 8px; text-align: center;
}
.ov-item.highlight { background: linear-gradient(135deg, #dbeafe 0%, #bfdbfe 100%); border-color: #3b82f6; }
.ov-item.wide { grid-column: span 2; }
.ov-val { font-size: 20px; font-weight: 700; color: #0f172a; font-family: ui-monospace, monospace; }
.ov-item.highlight .ov-val { color: #2563eb; }
.ov-lbl { font-size: 11px; color: #64748b; margin-top: 2px; }
.scene-wrapper { position: relative; flex: 1; min-height: 560px; border-radius: 12px; overflow: hidden; box-shadow: 0 8px 32px rgba(15, 23, 42, 0.2); }
.legend-panel {
  position: absolute; top: 16px; right: 16px; pointer-events: none;
  background: rgba(2, 5, 20, 0.7); border: 1px solid rgba(96, 165, 250, 0.3);
  border-radius: 8px; padding: 10px 14px; backdrop-filter: blur(8px);
  font-family: ui-monospace, monospace; font-size: 10px; color: #cbd5e1;
  letter-spacing: 0.05em; z-index: 10;
}
.legend-title { color: #60a5fa; font-weight: 700; margin-bottom: 6px; font-size: 10px; }
.lg-row, .ctrl-row { display: flex; align-items: center; gap: 6px; margin-bottom: 3px; }
.lg-row .dot, .ctrl-row .dot { width: 8px; height: 8px; border-radius: 50%; }
.lg-name { color: #e2e8f0; }
.task-form .form-row-2 { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
.log-card { min-height: 0; }
.log-list { font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 11px; max-height: 360px; overflow-y: auto; padding-right: 4px; }
.log-item { padding: 4px 6px; display: flex; gap: 8px; border-bottom: 1px dashed #f1f5f9; line-height: 1.4; }
.log-item .ts { color: #94a3b8; flex-shrink: 0; font-size: 10px; }
.log-item.success .msg { color: #16a34a; }
.log-item.error .msg { color: #dc2626; }
.log-item.schedule .msg { color: #2563eb; }
.log-item.pick .msg { color: #d97706; }
.log-item.warn .msg { color: #ca8a04; }
.empty { color: #cbd5e1; text-align: center; padding: 24px 0; font-size: 12px; }


/* === HUD 实时仪表 === */
.hud {
  position: absolute; top: 8px; left: 8px;
  background: rgba(15, 23, 42, 0.78);
  backdrop-filter: blur(6px);
  border: 1px solid rgba(96, 165, 250, 0.4);
  border-radius: 6px;
  padding: 8px 10px;
  font-family: ui-monospace, monospace;
  z-index: 10;
  pointer-events: none;
  min-width: 170px;
  box-shadow: 0 4px 12px rgba(0,0,0,0.3);
}
.hud-row { display: flex; justify-content: space-between; gap: 12px; font-size: 11px; line-height: 18px; }
.hd-lbl { color: #94a3b8; }
.hd-val { color: #60a5fa; font-weight: 700; }

/* === 视角预设按钮组 === */
:deep(.el-radio-button__inner) { font-size: 11px !important; padding: 6px 10px !important; }

</style>

<template>
  <el-popover
    placement="left"
    trigger="click"
    :width="360"
    popper-class="health-popover"
    :show-arrow="true"
    :hide-after="0"
    @show="onShow"
    @hide="onHide"
  >
    <template #reference>
      <div class="health-cell">
        <!-- 径向仪表盘 -->
        <div class="gauge-wrap">
          <svg :width="gaugeSize" :height="gaugeSize" :viewBox="'0 0 ' + gaugeSize + ' ' + gaugeSize">
            <circle :cx="cx" :cy="cy" :r="radius" fill="none" stroke="#f1f5f9" :stroke-width="stroke" />
            <circle
              :cx="cx" :cy="cy" :r="radius"
              fill="none"
              :stroke="result.levelColor"
              :stroke-width="stroke"
              :stroke-dasharray="circumference"
              :stroke-dashoffset="dashOffset"
              stroke-linecap="round"
              :transform="'rotate(-90 ' + cx + ' ' + cy + ')'"
              class="progress-ring"
            />
            <text :x="cx" :y="cy - 2" text-anchor="middle" font-size="18" font-weight="700" :fill="result.levelColor">
              {{ result.score }}
            </text>
            <text :x="cx" :y="cy + 12" text-anchor="middle" font-size="9" fill="#94a3b8" font-family="ui-monospace">
              SCORE
            </text>
          </svg>
        </div>

        <!-- 等级标签 + 趋势 -->
        <div class="meta">
          <div class="level" :style="{ color: result.levelColor }">
            {{ result.levelLabel }}
          </div>
          <div class="trend" v-if="trend">
            <span :class="'trend-' + trend.dir">
              {{ trend.dir === 'up' ? '↑' : trend.dir === 'down' ? '↓' : '→' }}
              {{ Math.abs(trend.delta) }}
            </span>
            <span class="trend-lbl">vs 上次</span>
          </div>
          <div class="hint">点击查看详情</div>
        </div>
      </div>
    </template>

    <!-- 弹窗内容：多维度评估 + 扣分项 -->
    <div class="health-detail">
      <div class="hd-header">
        <div class="hd-title">📊 {{ node.name }} · 健康度评估</div>
        <el-tag size="small" :style="{ background: result.levelColor + '22', color: result.levelColor, borderColor: result.levelColor }">
          {{ result.levelLabel }} · {{ result.score }}
        </el-tag>
      </div>

      <div v-if="!result.online" class="offline-banner">
        ⚠️ 节点离线，无法获取实时数据
      </div>

      <div class="hd-section">
        <div class="hd-section-title">多维度评分</div>
        <div v-for="d in dimList" :key="d.key" class="dim-row">
          <div class="dim-name">{{ d.label }}</div>
          <div class="dim-bar">
            <div class="dim-fill" :style="{ width: d.value + '%', background: d.color }"></div>
          </div>
          <div class="dim-val" :style="{ color: d.color }">{{ d.value.toFixed(0) }}</div>
        </div>
      </div>

      <div v-if="result.reasons.length" class="hd-section">
        <div class="hd-section-title reasons">⚠️ 扣分项（{{ result.reasons.length }}）</div>
        <div v-for="(r, i) in result.reasons" :key="i" class="reason-row">• {{ r }}</div>
      </div>

      <div v-else class="healthy">✅ 所有维度均正常</div>

      <div class="hd-foot">
        <span class="muted">
          评分公式：CPU/Mem/Load/BW 实时指标 + 容量/在线率/心跳 7 维加权
        </span>
      </div>
    </div>
  </el-popover>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { evalHealth, DIM_LABELS } from '@/utils/health'
import type { Metrics } from '@/types/agent'

const props = defineProps<{ node: Metrics }>()
const visible = ref(false)

const gaugeSize = 64
const cx = gaugeSize / 2
const cy = gaugeSize / 2
const radius = 26
const stroke = 6

const circumference = 2 * Math.PI * radius

const result = computed(() => evalHealth(props.node))
const dashOffset = computed(() => {
  const progress = result.value.score / 100
  return circumference * (1 - progress)
})

const dimList = computed(() => {
  const r = result.value
  return [
    { key: 'cpu', label: DIM_LABELS.cpu, value: r.dims.cpu, color: dimColor(r.dims.cpu) },
    { key: 'mem', label: DIM_LABELS.mem, value: r.dims.mem, color: dimColor(r.dims.mem) },
    { key: 'load', label: DIM_LABELS.load, value: r.dims.load, color: dimColor(r.dims.load) },
    { key: 'bandwidth', label: DIM_LABELS.bandwidth, value: r.dims.bandwidth, color: dimColor(r.dims.bandwidth) },
    { key: 'onlineRate', label: DIM_LABELS.onlineRate, value: r.dims.onlineRate, color: dimColor(r.dims.onlineRate) },
    { key: 'heartbeat', label: DIM_LABELS.heartbeat, value: r.dims.heartbeat, color: dimColor(r.dims.heartbeat) },
    { key: 'capacity', label: DIM_LABELS.capacity, value: r.dims.capacity, color: dimColor(r.dims.capacity) },
  ]
})

function dimColor(v: number): string {
  if (v >= 80) return '#10b981'
  if (v >= 60) return '#3b82f6'
  if (v >= 40) return '#f59e0b'
  return '#ef4444'
}

const trend = computed(() => {
  const k = 'health_' + props.node.name
  const prev = readPrev(k)
  if (prev == null) return null
  const delta = result.value.score - prev
  let dir: 'up' | 'down' | 'flat' = 'flat'
  if (delta > 0) dir = 'up'
  else if (delta < 0) dir = 'down'
  return { dir, delta }
})

function readPrev(k: string): number | null {
  const v = localStorage.getItem(k)
  if (v == null) return null
  return parseInt(v, 10)
}

watch(result, (v) => {
  try { localStorage.setItem('health_' + props.node.name, String(v.score)) } catch (e) {}
}, { immediate: true })

function onShow() { visible.value = true }
function onHide() { visible.value = false }
</script>

<style scoped>
.health-cell {
  display: flex;
  gap: 10px;
  padding: 4px;
  border-radius: 6px;
  cursor: pointer;
  transition: background 0.15s;
  min-width: 220px;
}
.health-cell:hover { background: #f8fafc; }
.gauge-wrap { flex-shrink: 0; }
.progress-ring { transition: stroke-dashoffset 0.6s ease; }
.meta { display: flex; flex-direction: column; gap: 2px; justify-content: center; }
.level { font-weight: 700; font-size: 13px; font-family: ui-monospace, monospace; }
.trend { font-size: 11px; display: flex; align-items: center; gap: 3px; }
.trend-up { color: #10b981; font-weight: 700; }
.trend-down { color: #ef4444; font-weight: 700; }
.trend-flat { color: #94a3b8; }
.trend-lbl { color: #94a3b8; font-size: 10px; }
.hint { font-size: 10px; color: #94a3b8; }
</style>

<style>
/* 全局：popover 内容（不能 scoped，el-popover 内容渲染到 body） */
.health-popover { padding: 0 !important; }
.health-popover .el-popper__arrow::before { background: #fff !important; border: 1px solid #e2e8f0; }
.health-popover { min-width: 340px !important; }
.health-detail { padding: 12px 14px; }
.health-detail .hd-header {
  display: flex; justify-content: space-between; align-items: center;
  padding-bottom: 8px; border-bottom: 1px solid #e2e8f0; margin-bottom: 10px;
}
.health-detail .hd-title { font-weight: 700; font-size: 13px; color: #0f172a; }
.health-detail .offline-banner {
  background: #fef2f2; color: #b91c1c; font-size: 11px; padding: 6px 10px;
  border-radius: 4px; margin-bottom: 10px; border: 1px solid #fecaca;
}
.health-detail .hd-section { margin-bottom: 10px; }
.health-detail .hd-section-title {
  font-size: 11px; font-weight: 700; color: #64748b;
  margin-bottom: 6px; text-transform: uppercase; letter-spacing: 0.5px;
}
.health-detail .hd-section-title.reasons { color: #f59e0b; text-transform: none; letter-spacing: 0; }
.health-detail .dim-row {
  display: grid; grid-template-columns: 80px 1fr 36px;
  gap: 6px; align-items: center; margin-bottom: 4px; font-size: 11px;
}
.health-detail .dim-name { color: #64748b; }
.health-detail .dim-bar { height: 8px; background: #f1f5f9; border-radius: 4px; overflow: hidden; }
.health-detail .dim-fill { height: 100%; border-radius: 4px; transition: width 0.4s ease; }
.health-detail .dim-val {
  font-family: ui-monospace, monospace; font-weight: 700; text-align: right; font-size: 11px;
}
.health-detail .reason-row {
  font-size: 11px; color: #475569; padding: 1px 0; line-height: 1.4;
}
.health-detail .healthy {
  margin-top: 4px; padding: 8px; text-align: center;
  background: #ecfdf5; color: #10b981; font-weight: 600; border-radius: 4px;
  font-size: 11px;
}
.health-detail .hd-foot { margin-top: 8px; padding-top: 8px; border-top: 1px dashed #e2e8f0; }
.health-detail .hd-foot .muted { color: #94a3b8; font-size: 10px; }
</style>

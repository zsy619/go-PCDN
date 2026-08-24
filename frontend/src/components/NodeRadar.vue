<template>
  <div class="node-radar" :class="{ picked }">
    <div class="r-header">
      <div class="r-name">{{ agent.name }}</div>
      <div class="r-region" :style="{ color: regionColor }">
        {{ regionLabel }}
      </div>
    </div>
    <svg :width="size" :height="size" :viewBox="'0 0 ' + size + ' ' + size" class="radar-svg">
      <g v-for="r in rings" :key="'ring-' + r">
        <polygon :points="polygonPoints(r / maxR)" fill="none" stroke="rgba(96, 165, 250, 0.2)" stroke-width="1" />
      </g>
      <line v-for="(a, i) in axes" :key="'axis-' + i"
        :x1="cx" :y1="cy"
        :x2="axisX(i, maxR)" :y2="axisY(i, maxR)"
        stroke="rgba(96, 165, 250, 0.3)" stroke-width="1" />
      <polygon :points="dataPoints" :fill="regionColor" fill-opacity="0.35" :stroke="regionColor" stroke-width="2" />
      <circle v-for="(a, i) in axes" :key="'dot-' + i"
        :cx="axisX(i, dataValues[i] * maxR)"
        :cy="axisY(i, dataValues[i] * maxR)"
        r="3" :fill="regionColor" stroke="#fff" stroke-width="1.5" />
      <text v-for="(a, i) in axes" :key="'label-' + i"
        :x="labelX(i)" :y="labelY(i)"
        text-anchor="middle" font-size="9" fill="#cbd5e1"
        font-family="ui-monospace, monospace">{{ a }}</text>
    </svg>
    <div class="r-stats">
      <div class="r-score">
        <span class="r-score-val">{{ total.toFixed(2) }}</span>
        <span class="r-score-lbl">SCORE</span>
      </div>
      <div v-if="score" class="r-breakdown">
        <div><b style="color:#10b981">+{{ score.same_region.toFixed(1) }}</b> region</div>
        <div><b style="color:#3b82f6">+{{ score.free_ratio_score.toFixed(2) }}</b> free</div>
        <div><b style="color:#f59e0b">{{ score.load_score.toFixed(1) }}</b> load</div>
      </div>
      <div v-else class="r-breakdown muted">
        <div>暂无评分数据</div>
        <div>{{ agent.cpu_percent.toFixed(0) }}% CPU · {{ agent.mem_percent.toFixed(0) }}% MEM</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { REGION_COLORS, REGION_NAMES } from '@/utils/earth'
import type { Metrics } from '@/types/agent'
import type { ScoreBreakdown } from '@/api/decisions'

const props = defineProps<{
  agent: Metrics
  score?: ScoreBreakdown
  picked?: boolean
}>()

const size = 200
const cx = size / 2
const cy = size / 2
const maxR = 70
const rings = [0.25, 0.5, 0.75, 1.0]
const axes = ['地域', '空闲', '在线', '负载', '带宽']

const regionColor = computed(() => {
  const c = REGION_COLORS[props.agent.region] ?? REGION_COLORS.unknown
  return '#' + c.toString(16).padStart(6, '0')
})
const regionLabel = computed(() => REGION_NAMES[props.agent.region] || props.agent.region)

const dataValues = computed(() => {
  const s = props.score
  if (!s) {
    return [0, 1 - props.agent.cpu_percent / 100, 1, 1 - props.agent.cpu_percent / 100, Math.min(1, props.agent.up_bw_mbps / 100)]
  }
  return [s.same_region_hit ? 1 : 0, s.free_ratio, s.online_rate, Math.max(0, 1 - Math.abs(s.load_score) / 2), Math.min(1, s.bandwidth_mbps / 100)]
})

const total = computed(() => {
  if (!props.score) return 0
  // 防御：API 返回的 score 对象可能缺字段
  const v = props.score.total
  return typeof v === 'number' ? v : 0
})

function angle(i: number) { return -Math.PI / 2 + (i * 2 * Math.PI) / axes.length }
function axisX(i: number, r: number) { return cx + Math.cos(angle(i)) * r }
function axisY(i: number, r: number) { return cy + Math.sin(angle(i)) * r }
function labelX(i: number) { return cx + Math.cos(angle(i)) * (maxR + 14) }
function labelY(i: number) { return cy + Math.sin(angle(i)) * (maxR + 14) + 3 }
function polygonPoints(scale: number) {
  const pts: string[] = []
  for (let i = 0; i < axes.length; i++) pts.push(axisX(i, scale * maxR) + ',' + axisY(i, scale * maxR))
  return pts.join(' ')
}
const dataPoints = computed(() => {
  const pts: string[] = []
  for (let i = 0; i < axes.length; i++) pts.push(axisX(i, dataValues.value[i] * maxR) + ',' + axisY(i, dataValues.value[i] * maxR))
  return pts.join(' ')
})
</script>

<style scoped>
.node-radar {
  background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%);
  border-radius: 8px; padding: 10px;
  color: #e2e8f0; min-height: 280px;
  border: 1px solid rgba(96, 165, 250, 0.15);
  transition: all 0.2s;
}
.node-radar:hover { border-color: rgba(96, 165, 250, 0.5); transform: translateY(-2px); }
.node-radar.picked { border-color: #10b981; box-shadow: 0 0 16px rgba(16, 185, 129, 0.3); }
.r-header { display: flex; justify-content: space-between; margin-bottom: 4px; }
.r-name { font-weight: 700; font-size: 13px; }
.r-region { font-size: 11px; }
.radar-svg { display: block; margin: 0 auto; }
.r-stats { margin-top: 4px; }
.r-score { display: flex; align-items: baseline; gap: 4px; padding: 6px 0; border-top: 1px solid rgba(96, 165, 250, 0.2); }
.r-score-val { font-size: 22px; font-weight: 700; font-family: ui-monospace, monospace; color: #10b981; }
.r-score-lbl { font-size: 9px; color: #94a3b8; letter-spacing: 0.1em; }
.r-breakdown { display: flex; flex-wrap: wrap; gap: 6px; font-size: 10px; color: #94a3b8; margin-top: 4px; font-family: ui-monospace, monospace; }
.r-breakdown.muted { color: #475569; }
</style>

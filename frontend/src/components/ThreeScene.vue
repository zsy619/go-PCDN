// ============================================================
// ThreeScene.vue · 深度优化版
//
// 设计目标：
//  1. 真实星空背景（粒子）+ 大气辉光
//  2. 地球：中国/东半球为中心视角，中国陆域 + 世界主要国家轮廓
//  3. 调度中心（北京）：立体八面体核心 + 多层旋转环
//  4. 边缘节点：脉冲光柱 + 双层光环 + 旋转环 + 数据标签
//  5. 调度动画：粒子流沿贝塞尔曲线从调度中心→节点
//  6. 节点选中：扩散波 + 名称标签 + 连接线高亮
//  7. 交互：鼠标拖拽旋转、滚轮缩放、点击节点高亮
// ============================================================

<template>
  <div ref="containerRef" class="three-container">
    <canvas ref="canvasRef" />
    <!-- HUD overlay -->
    <div class="hud-overlay">
      <div class="hud-tl">
        <div class="hud-title">PCDN · EDGE COMPUTING</div>
        <div class="hud-sub">{{ agents.length }} NODES ONLINE · REAL-TIME DISPATCH</div>
      </div>
      <div class="hud-br">
        <div class="hud-stat">
          <span class="label">CAM</span>
          <span class="value">{{ camInfo }}</span>
        </div>
        <div class="hud-stat">
          <span class="label">FPS</span>
          <span class="value">{{ fps }}</span>
        </div>
      </div>
      <div class="hud-bl" v-if="activeAgent">
        <div class="focus-card">
          <div class="focus-name">{{ activeAgent.name }}</div>
          <div class="focus-region">{{ regionName(activeAgent.region) }} · {{ activeAgent.isp }}</div>
          <div class="focus-metrics">
            <div><b>{{ activeAgent.cpu_percent.toFixed(1) }}%</b> CPU</div>
            <div><b>{{ activeAgent.mem_percent.toFixed(1) }}%</b> MEM</div>
            <div><b>{{ activeAgent.up_bw_mbps.toFixed(1) }}</b> Mbps ↑</div>
            <div><b>{{ (activeAgent.served_bytes/1024/1024).toFixed(2) }}</b> MB served</div>
          </div>
          <div class="focus-coord">📍 {{ activeAgent.lat.toFixed(2) }}°, {{ activeAgent.lng.toFixed(2) }}°</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref, watch, computed } from 'vue'
import * as THREE from 'three'
import {
  latLngToVec3,
  REGION_COLORS,
  REGION_NAMES,
  CHINA_OUTLINE,
  WORLD_OUTLINES
} from '@/utils/earth'
import type { Metrics } from '@/types/agent'

// ============== 常量 ==============
// 调度器中心（北京）
const SCHEDULER_LAT = 39.9
const SCHEDULER_LNG = 116.4
const EARTH_R = 5

// ============== Props ==============
interface Props {
  agents: Metrics[]
  activeNodeName?: string | null
}
const props = defineProps<Props>()
const emit = defineEmits<{ (e: 'pick', name: string): void }>()

// ============== Refs ==============
const containerRef = ref<HTMLDivElement>()
const canvasRef = ref<HTMLCanvasElement>()
const camInfo = ref('θ0.0° φ45.0° r14.0')
const fps = ref(60)

// ============== 状态 ==============
let renderer: THREE.WebGLRenderer | null = null
let scene: THREE.Scene | null = null
let camera: THREE.PerspectiveCamera | null = null
let earth: THREE.Group | null = null
let earthGroup: THREE.Group | null = null  // 用于初始旋转到中国
let schedulerGroup: THREE.Group | null = null
const nodeMarkers = new Map<string, {
  group: THREE.Group
  bar: THREE.Mesh
  glow: THREE.Sprite
  ring1: THREE.Mesh
  ring2: THREE.Mesh
  pulse: THREE.Mesh
  pos: THREE.Vector3
  label: HTMLDivElement | null
  halo: THREE.Mesh
  haloMat: THREE.MeshBasicMaterial
}>()
const beams = new Map<string, THREE.Line>()
const particleStreams = new Map<string, {
  positions: Float32Array
  geometry: THREE.BufferGeometry
  material: THREE.PointsMaterial
  points: THREE.Points
  curve: THREE.QuadraticBezierCurve3
  offset: number
}>()
let activeBeam: { line: THREE.Line; progress: number; target: string } | null = null
let activeBeamScoreLabel: THREE.Sprite | null = null
let activeBeamScoreRing: THREE.Mesh | null = null
let activeBeamScore = 0
let animId: number | null = null

// 流星雨粒子系统（30 颗向下落）
const METEOR_COUNT = 30
type Meteor = { points: THREE.Points; vel: THREE.Vector3; positions: Float32Array; geometry: THREE.BufferGeometry }
let meteorShower: Meteor[] = []

// 节点扩散波（选中时生成 2 圈同心环，1.5s 生命周期）
type WaveRing = { mesh: THREE.Mesh; born: number; life: number; baseR: number }
const waveRings: WaveRing[] = []
const WAVE_LIFE = 1.5  // 秒

// 节点间数据流动脉冲线
type InterPulse = { line: THREE.Line; born: number; life: number; mat: THREE.LineBasicMaterial }
const interPulses: InterPulse[] = []
const PULSE_LIFE = 2.0  // 秒
let nextInterPulse = 0  // 下一次生成节点间脉冲的时间戳
// 自实现 clock（避免 THREE.Clock deprecation warning）
const clock = (() => {
  const start = performance.now()
  let prev = start
  return {
    getElapsedTime: () => (performance.now() - start) / 1000,
    getDelta: () => {
      const now = performance.now()
      const d = (now - prev) / 1000
      prev = now
      return d
    }
  }
})()

// === M5 新增：状态声明 ===
// (1) 调度中心增强（金字塔 + 光柱 + 跟随环）
let schedulerPyramid: THREE.Mesh | null = null     // 八面体（独立于 earthGroup，可让 camera 飞近）
let schedulerBeam: THREE.Mesh | null = null        // 垂直光柱
let schedulerFollowRing: THREE.Mesh | null = null  // 旋转环
const schedulerCenterWorld = new THREE.Vector3()    // 北京坐标（世界坐标缓存）

// (2) 网络延迟动画（贝塞尔曲线 + 小球 + trail）
type NetworkPulse = {
  curve: THREE.QuadraticBezierCurve3
  ball: THREE.Mesh
  ballMat: THREE.MeshBasicMaterial
  trail: THREE.Points
  trailPositions: Float32Array
  trailGeo: THREE.BufferGeometry
  trailMat: THREE.PointsMaterial
  born: number
  life: number
  fromPos: THREE.Vector3
  toPos: THREE.Vector3
  color: number
  history: THREE.Vector3[]
}
const networkPulses: NetworkPulse[] = []
const NETWORK_PULSE_LIFE = 1.5  // 秒
const TRAIL_LEN = 12

// (3) 节点光环脉冲：在 nodeMarkers entry 上动态附加 halo（active_tasks 驱动）
//    TS 静态类型不便扩展，用 any 在 animate 中访问
type NodeHalo = { mesh: THREE.Mesh; mat: THREE.MeshBasicMaterial; baseScale: number }

// (4) 调度热力图：地面密度层 + 每节点 radial gradient spot
let heatmapShell: THREE.Mesh | null = null
type HeatSpot = {
  sprite: THREE.Sprite
  mat: THREE.SpriteMaterial
  pos: THREE.Vector3
  baseOpacity: number
}
const heatSpots = new Map<string, HeatSpot>()

// (5) 镜头星光晕：3 个 sprite 挂在 camera 上（不是 scene）
const lensFlares: THREE.Sprite[] = []
const lensFlareMats: THREE.SpriteMaterial[] = []
let mouseDown = false
let mouseX = 0, mouseY = 0
let lastFpsTime = 0
let frameCount = 0

// 相机：当前值 + 目标值（用于平滑飞行）
const CAM_DEFAULT = {
  theta: Math.PI / 1.4,
  phi: Math.PI / 3.2,
  dist: 13
}
let camTheta = CAM_DEFAULT.theta
let camPhi = CAM_DEFAULT.phi
let camDist = CAM_DEFAULT.dist
let camTargetTheta = camTheta
let camTargetPhi = camPhi
let camTargetDist = camDist
// 飞行状态（per-frame ease）
let flyFrom: { theta: number; phi: number; dist: number } | null = null
let flyToPos: { theta: number; phi: number; dist: number } | null = null
let flyStart = 0
const FLY_DURATION = 1.2  // 秒

const activeAgent = computed(() =>
  props.agents.find(a => a.name === props.activeNodeName) || null
)

function regionName(r: string) { return REGION_NAMES[r] || r }

// ============== 辅助 ==============
function hexToRgb(hex: number): string {
  return ((hex >> 16) & 255) + ',' + ((hex >> 8) & 255) + ',' + (hex & 255)
}

function makeGlowTexture(color: number, alphaBoost = 1): THREE.Texture {
  const c = document.createElement('canvas')
  c.width = c.height = 128
  const ctx = c.getContext('2d')!
  const grd = ctx.createRadialGradient(64, 64, 0, 64, 64, 64)
  grd.addColorStop(0, `rgba(255,255,255,${0.95 * alphaBoost})`)
  grd.addColorStop(0.3, `rgba(${hexToRgb(color)},${0.85 * alphaBoost})`)
  grd.addColorStop(1, `rgba(${hexToRgb(color)},0)`)
  ctx.fillStyle = grd
  ctx.fillRect(0, 0, 128, 128)
  const tex = new THREE.CanvasTexture(c)
  return tex
}

// ============== 星空 ==============
function createStarField(): THREE.Points {
  const count = 3000
  const positions = new Float32Array(count * 3)
  const sizes = new Float32Array(count)
  const colors = new Float32Array(count * 3)
  for (let i = 0; i < count; i++) {
    // 在大球面上均匀分布
    const u = Math.random()
    const v = Math.random()
    const theta = 2 * Math.PI * u
    const phi = Math.acos(2 * v - 1)
    const r = 80 + Math.random() * 20
    positions[i * 3] = r * Math.sin(phi) * Math.cos(theta)
    positions[i * 3 + 1] = r * Math.cos(phi)
    positions[i * 3 + 2] = r * Math.sin(phi) * Math.sin(theta)
    sizes[i] = 0.3 + Math.random() * 1.2
    // 偏蓝白/淡黄
    const tint = Math.random()
    if (tint < 0.7) {
      colors[i * 3] = 0.9 + Math.random() * 0.1
      colors[i * 3 + 1] = 0.92 + Math.random() * 0.08
      colors[i * 3 + 2] = 1.0
    } else if (tint < 0.9) {
      colors[i * 3] = 1.0
      colors[i * 3 + 1] = 0.95
      colors[i * 3 + 2] = 0.7
    } else {
      colors[i * 3] = 0.6
      colors[i * 3 + 1] = 0.7
      colors[i * 3 + 2] = 1.0
    }
  }
  const geo = new THREE.BufferGeometry()
  geo.setAttribute('position', new THREE.BufferAttribute(positions, 3))
  geo.setAttribute('color', new THREE.BufferAttribute(colors, 3))
  geo.setAttribute('size', new THREE.BufferAttribute(sizes, 1))
  const mat = new THREE.PointsMaterial({
    size: 0.15,
    vertexColors: true,
    transparent: true,
    opacity: 0.9,
    sizeAttenuation: true,
    depthWrite: false
  })
  return new THREE.Points(geo, mat)
}

// ============== 流星雨 ==============
// 30 颗独立流星，每颗是一个 Points（1 个点），朝 -Y 方向下落。
// 超出地球半径（< EARTH_R*0.9 视为穿入地表）后 reset 到顶部随机位置。
function createMeteorShower(): Meteor[] {
  const arr: Meteor[] = []
  for (let i = 0; i < METEOR_COUNT; i++) {
    const positions = new Float32Array(3)
    positions[0] = (Math.random() - 0.5) * 100
    positions[1] = 30 + Math.random() * 30  // 顶部 30~60
    positions[2] = (Math.random() - 0.5) * 100
    const geometry = new THREE.BufferGeometry()
    geometry.setAttribute('position', new THREE.BufferAttribute(positions, 3))
    const material = new THREE.PointsMaterial({
      color: 0xffffff,
      size: 0.35,
      transparent: true,
      opacity: 0.9,
      blending: THREE.AdditiveBlending,
      depthWrite: false,
      sizeAttenuation: true
    })
    const points = new THREE.Points(geometry, material)
    // 速度：向下为主，带轻微 X/Z 漂移
    const vel = new THREE.Vector3(
      (Math.random() - 0.5) * 1.2,
      -(2.5 + Math.random() * 3.0),
      (Math.random() - 0.5) * 1.2
    )
    arr.push({ points, vel, positions, geometry })
  }
  return arr
}

// ============== 地球 ==============
function createEarth(): { group: THREE.Group; earth: THREE.Mesh } {
  const group = new THREE.Group()

  // 地球主体：夜间蓝调（深海蓝） + emissive 城市微弱辉光底色
  // emissive=#0a1a2f 让暗面带蓝光，再叠加 emissiveIntensity=0.3 形成
  // "夜间地球 + 城市灯火隐约可见" 的氛围。
  const earthGeo = new THREE.SphereGeometry(EARTH_R, 96, 96)
  const earthMat = new THREE.MeshPhongMaterial({
    color: 0x0a1a2f,           // 主体色：深夜海蓝
    emissive: 0x0a1a2f,        // 微弱底光：城市灯火的暖冷底色
    emissiveIntensity: 0.3,
    shininess: 18,
    transparent: true,
    opacity: 0.97,
    specular: 0x2266aa
  })
  const earthMesh = new THREE.Mesh(earthGeo, earthMat)
  group.add(earthMesh)

  // ============ 大气辉光：双层（inner blue glow + outer cyan ring） ============
  // 内层：贴近表面的蓝色光晕（BackSide Fresnel）
  const atmoInnerGeo = new THREE.SphereGeometry(EARTH_R * 1.04, 64, 64)
  const atmoInnerMat = new THREE.ShaderMaterial({
    vertexShader: `
      varying vec3 vNormal;
      void main() {
        vNormal = normalize(normalMatrix * normal);
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
      }
    `,
    fragmentShader: `
      varying vec3 vNormal;
      void main() {
        // 内层：深蓝辉光（短衰减、强对比）
        float intensity = pow(0.78 - dot(vNormal, vec3(0.0, 0.0, 1.0)), 2.2);
        gl_FragColor = vec4(0.28, 0.55, 1.0, 1.0) * intensity;
      }
    `,
    side: THREE.BackSide,
    blending: THREE.AdditiveBlending,
    transparent: true,
    depthWrite: false
  })
  const atmoInner = new THREE.Mesh(atmoInnerGeo, atmoInnerMat)
  group.add(atmoInner)

  // 外层：青色光环（更大半径、更柔和，模拟电离层散射）
  const atmoOuterGeo = new THREE.SphereGeometry(EARTH_R * 1.18, 64, 64)
  const atmoOuterMat = new THREE.ShaderMaterial({
    vertexShader: `
      varying vec3 vNormal;
      void main() {
        vNormal = normalize(normalMatrix * normal);
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
      }
    `,
    fragmentShader: `
      varying vec3 vNormal;
      void main() {
        // 外层：青色光环（更平缓、更靠边缘），形成环状外观
        float rim = 1.0 - max(dot(vNormal, vec3(0.0, 0.0, 1.0)), 0.0);
        float intensity = pow(rim, 4.0) * 0.55;
        gl_FragColor = vec4(0.45, 0.85, 1.0, 1.0) * intensity;
      }
    `,
    side: THREE.BackSide,
    blending: THREE.AdditiveBlending,
    transparent: true,
    depthWrite: false
  })
  const atmoOuter = new THREE.Mesh(atmoOuterGeo, atmoOuterMat)
  group.add(atmoOuter)

  // 经纬网格
  const grid = new THREE.Group()
  const gridMat = new THREE.LineBasicMaterial({ color: 0x60a5fa, transparent: true, opacity: 0.18 })
  for (let lat = -60; lat <= 60; lat += 20) {
    const pts: THREE.Vector3[] = []
    for (let lng = -180; lng <= 180; lng += 2) {
      pts.push(latLngToVec3(lat, lng, EARTH_R * 1.003))
    }
    const geo = new THREE.BufferGeometry().setFromPoints(pts)
    grid.add(new THREE.Line(geo, gridMat))
  }
  for (let lng = -180; lng <= 180; lng += 20) {
    const pts: THREE.Vector3[] = []
    for (let lat = -80; lat <= 80; lat += 2) {
      pts.push(latLngToVec3(lat, lng, EARTH_R * 1.003))
    }
    const geo = new THREE.BufferGeometry().setFromPoints(pts)
    grid.add(new THREE.Line(geo, gridMat))
  }
  group.add(grid)

  // 中国陆域（绿色填充 + 金色描边）
  CHINA_OUTLINE.forEach((poly, idx) => {
    const pts = poly.map(([lat, lng]) => latLngToVec3(lat, lng, EARTH_R * 1.005))
    pts.push(pts[0])
    // 填充
    const fillShape = new THREE.Shape(pts.map(p => new THREE.Vector2(p.x, p.y)))
    // 由于点在球面上不能直接用 Shape，改用 Line
    const geo = new THREE.BufferGeometry().setFromPoints(pts)
    const fillMat = new THREE.LineBasicMaterial({
      color: idx === 0 ? 0x22c55e : 0xfacc15,
      transparent: true,
      opacity: idx === 0 ? 0.85 : 0.95,
      linewidth: 2
    })
    const line = new THREE.LineLoop(geo, fillMat)
    group.add(line)

    // 给大陆加一层半透明圆点（点缀）
    if (idx === 0) {
      const dotGeo = new THREE.BufferGeometry()
      const dotCount = 200
      const dotPos = new Float32Array(dotCount * 3)
      for (let i = 0; i < dotCount; i++) {
        const seg = Math.floor(Math.random() * (poly.length - 1))
        const t = Math.random()
        const a = poly[seg]
        const b = poly[seg + 1]
        const lat = a[0] + (b[0] - a[0]) * t + (Math.random() - 0.5) * 2
        const lng = a[1] + (b[1] - a[1]) * t + (Math.random() - 0.5) * 3
        const v = latLngToVec3(lat, lng, EARTH_R * 1.006)
        dotPos[i * 3] = v.x
        dotPos[i * 3 + 1] = v.y
        dotPos[i * 3 + 2] = v.z
      }
      dotGeo.setAttribute('position', new THREE.BufferAttribute(dotPos, 3))
      const dotMat = new THREE.PointsMaterial({
        color: 0x4ade80,
        size: 0.06,
        transparent: true,
        opacity: 0.7,
        sizeAttenuation: true,
        depthWrite: false
      })
      group.add(new THREE.Points(dotGeo, dotMat))
    }
  })

  // 世界主要国家轮廓（淡白色细线）
  Object.entries(WORLD_OUTLINES).forEach(([_, poly]) => {
    const pts = poly.map(([lat, lng]) => latLngToVec3(lat, lng, EARTH_R * 1.003))
    const geo = new THREE.BufferGeometry().setFromPoints(pts)
    const mat = new THREE.LineBasicMaterial({
      color: 0x93c5fd, transparent: true, opacity: 0.35
    })
    group.add(new THREE.Line(geo, mat))
  })

  // 旋转整个 group，让中国面向相机
  // 北京 lng=116.4，对应 theta = (116.4 + 180) * π/180 ≈ 5.18 rad
  // 我们的球坐标中 theta=0 对应 -180 经度，所以要让 theta = 5.18 转到相机正前方
  // 相机当前 camTheta = π/1.4 ≈ 2.245 rad
  // 让 group 旋转 Y 轴让 116.4° 在前方：Y 旋转 = π - theta_beijing
  const beijingTheta = (SCHEDULER_LNG + 180) * Math.PI / 180
  group.rotation.y = beijingTheta - Math.PI

  return { group, earth: earthMesh }
}

// ============== 调度中心（北京） ==============
function createScheduler(): THREE.Group {
  const g = new THREE.Group()

  // 中心八面体（M5 新增：金色自转发光体，作为视觉锚点）
  const core = new THREE.Mesh(
    new THREE.OctahedronGeometry(0.22, 0),
    new THREE.MeshBasicMaterial({ color: 0xfbbf24 }) // 纯金 #fbbf24
  )
  g.add(core)
  ;(g as any).__core = core   // 暴露给 animate() 用于自转

  // 内层金球
  const inner = new THREE.Mesh(
    new THREE.SphereGeometry(0.13, 24, 24),
    new THREE.MeshBasicMaterial({ color: 0xfff7c2 })
  )
  g.add(inner)

  // 3 层旋转环（不同速度、不同轴）
  const ringSpecs = [
    { r: 0.4, t: 0.012, ax: 'z', speed: 1.2, color: 0xfde047 },
    { r: 0.55, t: 0.008, ax: 'x', speed: -0.9, color: 0xfacc15 },
    { r: 0.7, t: 0.006, ax: 'y', speed: 1.6, color: 0xf59e0b }
  ]
  ringSpecs.forEach(s => {
    const ring = new THREE.Mesh(
      new THREE.TorusGeometry(s.r, s.t, 6, 80),
      new THREE.MeshBasicMaterial({
        color: s.color, transparent: true, opacity: 0.85
      })
    )
    if (s.ax === 'x') ring.rotation.x = Math.PI / 2
    if (s.ax === 'y') ring.rotation.y = Math.PI / 2
    ;(ring as any).__speed = s.speed
    ;(ring as any).__axis = s.ax
    g.add(ring)
  })

  // 8 方向光锥
  for (let i = 0; i < 8; i++) {
    const ang = (i / 8) * Math.PI * 2
    const cone = new THREE.Mesh(
      new THREE.ConeGeometry(0.05, 0.25, 6),
      new THREE.MeshBasicMaterial({ color: 0xfbbf24 })
    )
    cone.position.set(Math.cos(ang) * 0.85, 0, Math.sin(ang) * 0.85)
    cone.lookAt(cone.position.clone().multiplyScalar(2))
    cone.rotateX(Math.PI / 2)
    g.add(cone)
  }

  // 中心辉光精灵
  const glow = new THREE.Sprite(new THREE.SpriteMaterial({
    map: makeGlowTexture(0xfbbf24, 1.4),
    transparent: true, depthWrite: false, blending: THREE.AdditiveBlending
  }))
  glow.scale.set(1.2, 1.2, 1)
  g.add(glow)

  // ============ M5 新增：垂直向上光柱（additive blending） ============
  // CylinderGeometry：高 0.8，半径 0.06，additive blending 营造光柱穿透感
  const beamGeo = new THREE.CylinderGeometry(0.06, 0.06, 0.8, 16, 1, true)
  const beamMat = new THREE.MeshBasicMaterial({
    color: 0xfbbf24,
    transparent: true,
    opacity: 0.55,
    blending: THREE.AdditiveBlending,
    depthWrite: false,
    side: THREE.DoubleSide
  })
  const beam = new THREE.Mesh(beamGeo, beamMat)
  // 让光柱竖直向上：geometry 默认沿 Y 轴 → translate 让底端在原点，顶端朝 +Y
  beam.position.set(0, 0.4, 0)  // 底端 0，顶端 0.8
  g.add(beam)
  ;(g as any).__beam = beam

  // ============ M5 新增：跟随旋转环（RingGeometry 平躺，XZ 平面） ============
  const followGeo = new THREE.RingGeometry(0.45, 0.52, 64)
  const followMat = new THREE.MeshBasicMaterial({
    color: 0xfbbf24,
    transparent: true,
    opacity: 0.6,
    side: THREE.DoubleSide,
    blending: THREE.AdditiveBlending,
    depthWrite: false
  })
  const followRing = new THREE.Mesh(followGeo, followMat)
  // RingGeometry 默认在 XY 平面，旋转 -90° 让它平躺在 XZ 平面（贴水平面）
  followRing.rotation.x = -Math.PI / 2
  g.add(followRing)
  ;(g as any).__followRing = followRing

  return g
}

// ============== 节点标记 ==============
function createNodeMarker(m: Metrics) {
  const color = REGION_COLORS[m.region] ?? REGION_COLORS.unknown
  const g = new THREE.Group()

  // 立柱（CPU 越高越高）
  const height = 0.4 + (m.cpu_percent / 100) * 2.2
  const bar = new THREE.Mesh(
    new THREE.CylinderGeometry(0.05, 0.05, height, 12),
    new THREE.MeshBasicMaterial({ color, transparent: true, opacity: 0.92 })
  )
  g.add(bar)

  // 节点圆点辉光
  const glow = new THREE.Sprite(new THREE.SpriteMaterial({
    map: makeGlowTexture(color, 1.2),
    transparent: true, depthWrite: false, blending: THREE.AdditiveBlending
  }))
  glow.scale.set(0.65, 0.65, 1)
  g.add(glow)

  // 内层旋转环（贴地面）
  const ring1 = new THREE.Mesh(
    new THREE.TorusGeometry(0.18, 0.008, 6, 48),
    new THREE.MeshBasicMaterial({ color, transparent: true, opacity: 0.9 })
  )
  g.add(ring1)

  // 外层反向旋转环
  const ring2 = new THREE.Mesh(
    new THREE.TorusGeometry(0.28, 0.006, 6, 48),
    new THREE.MeshBasicMaterial({ color, transparent: true, opacity: 0.6 })
  )
  ring2.rotation.x = Math.PI / 2
  g.add(ring2)

  // 脉冲球（叠加在内圈中心）
  const pulse = new THREE.Mesh(
    new THREE.SphereGeometry(0.07, 12, 12),
    new THREE.MeshBasicMaterial({ color: 0xffffff, transparent: true, opacity: 0.9 })
  )
  g.add(pulse)

  // ============ M5 新增：节点光环脉冲（RingGeometry） ============
  // 基半径 = 当前节点 mesh scale + 0.4（≈0.4–0.7），用 sin(t)*active_tasks*0.05 驱动
  // active_tasks=0 时静止（scale 保持 1.0），每 +1 个任务脉动幅度 +30%
  const haloR = 0.4
  const haloGeo = new THREE.RingGeometry(haloR * 0.92, haloR * 1.0, 48)
  const haloMat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: 0.5,
    side: THREE.DoubleSide,
    blending: THREE.AdditiveBlending,
    depthWrite: false
  })
  const halo = new THREE.Mesh(haloGeo, haloMat)
  // 平躺：RingGeometry 默认 XY 平面，绕 X 旋转 -90° 平躺到 XZ
  halo.rotation.x = -Math.PI / 2
  g.add(halo)

  return { group: g, bar, glow, ring1, ring2, pulse, pos: new THREE.Vector3(), label: null as HTMLDivElement | null, halo, haloMat }
}

// ============== 粒子流（任务分发） ==============
function createParticleStream(start: THREE.Vector3, end: THREE.Vector3, color: number) {
  const mid = start.clone().add(end).multiplyScalar(0.5)
  mid.normalize().multiplyScalar(EARTH_R * 1.6)
  const curve = new THREE.QuadraticBezierCurve3(start, mid, end)
  const count = 20
  const positions = new Float32Array(count * 3)
  for (let i = 0; i < count; i++) {
    const t = i / count
    const p = curve.getPoint(t)
    positions[i * 3] = p.x
    positions[i * 3 + 1] = p.y
    positions[i * 3 + 2] = p.z
  }
  const geo = new THREE.BufferGeometry()
  geo.setAttribute('position', new THREE.BufferAttribute(positions, 3))
  const mat = new THREE.PointsMaterial({
    color,
    size: 0.18,
    transparent: true,
    opacity: 0.9,
    blending: THREE.AdditiveBlending,
    depthWrite: false,
    sizeAttenuation: true
  })
  const points = new THREE.Points(geo, mat)
  return { positions, geometry: geo, material: mat, points, curve, offset: 0 }
}

// ============== 扩散波：在指定节点位置生成 2 圈同心环 ==============
// 环的基半径 0.15，1.5s 内扩到 0.525，透明度 0.8 → 0
function spawnWaveRings(pos: THREE.Vector3, color: number) {
  // 2 圈错开 0.15s 形成接力扩散效果
  for (let i = 0; i < 2; i++) {
    const ring = new THREE.Mesh(
      new THREE.RingGeometry(1.0, 1.04, 64),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: 0.8,
        side: THREE.DoubleSide,
        depthWrite: false,
        blending: THREE.AdditiveBlending
      })
    )
    // 让环贴地球表面（朝外法线）
    const normal = pos.clone().normalize()
    ring.position.copy(pos.clone().add(normal.clone().multiplyScalar(0.02)))
    ring.lookAt(ring.position.clone().add(normal))
    ring.scale.set(0.15, 0.15, 1)
    scene!.add(ring)
    waveRings.push({ mesh: ring, born: clock.getElapsedTime() + i * 0.15, life: WAVE_LIFE, baseR: 0.15 })
  }
}

// ============== 节点间数据流动：随机挑两个节点画一条脉冲线 ==============
function spawnInterPulse() {
  if (!scene) return
  const names = Array.from(nodeMarkers.keys())
  if (names.length < 2) return
  const a = names[Math.floor(Math.random() * names.length)]
  let b = names[Math.floor(Math.random() * names.length)]
  // 简单去重避免同点
  let tries = 0
  while (b === a && tries < 5) { b = names[Math.floor(Math.random() * names.length)]; tries++ }
  const ea = nodeMarkers.get(a)!
  const eb = nodeMarkers.get(b)!
  const start = ea.pos.clone().multiplyScalar(1.05)
  const end = eb.pos.clone().multiplyScalar(1.05)
  const mid = start.clone().add(end).multiplyScalar(0.5)
  mid.normalize().multiplyScalar(EARTH_R * 1.25)
  const curve = new THREE.QuadraticBezierCurve3(start, mid, end)
  const pts = curve.getPoints(40)
  const geo = new THREE.BufferGeometry().setFromPoints(pts)
  const mat = new THREE.LineBasicMaterial({
    color: 0x60a5fa,
    transparent: true,
    opacity: 0.5,
    blending: THREE.AdditiveBlending,
    depthWrite: false
  })
  const line = new THREE.Line(geo, mat)
  scene.add(line)
  interPulses.push({ line, born: clock.getElapsedTime(), life: PULSE_LIFE, mat })
}

// ============== 评分 Sprite 工具：动态文字 → CanvasTexture ==============
function makeScoreSprite(initial: string, color: number): { sprite: THREE.Sprite; update: (txt: string) => void } {
  const canvas = document.createElement('canvas')
  canvas.width = 256
  canvas.height = 128
  const tex = new THREE.CanvasTexture(canvas)
  tex.minFilter = THREE.LinearFilter
  const mat = new THREE.SpriteMaterial({
    map: tex,
    transparent: true,
    depthWrite: false,
    depthTest: false
  })
  const sprite = new THREE.Sprite(mat)
  sprite.scale.set(1.2, 0.6, 1)
  function paint(txt: string) {
    const ctx = canvas.getContext('2d')!
    ctx.clearRect(0, 0, 256, 128)
    // 背景胶囊
    ctx.fillStyle = 'rgba(15, 23, 42, 0.85)'
    roundRect(ctx, 8, 28, 240, 72, 12)
    ctx.fill()
    ctx.strokeStyle = '#' + color.toString(16).padStart(6, '0')
    ctx.lineWidth = 2
    roundRect(ctx, 8, 28, 240, 72, 12)
    ctx.stroke()
    // 标题
    ctx.fillStyle = '#94a3b8'
    ctx.font = 'bold 14px ui-monospace, Menlo, monospace'
    ctx.textAlign = 'center'
    ctx.fillText('SCHEDULER SCORE', 128, 50)
    // 主数值
    ctx.fillStyle = '#' + color.toString(16).padStart(6, '0')
    ctx.font = 'bold 32px ui-monospace, Menlo, monospace'
    ctx.fillText(txt, 128, 90)
    tex.needsUpdate = true
  }
  paint(initial)
  ;(tex as any).__updateText = paint
  return { sprite, update: paint }
}

function roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.arcTo(x + w, y, x + w, y + h, r)
  ctx.arcTo(x + w, y + h, x, y + h, r)
  ctx.arcTo(x, y + h, x, y, r)
  ctx.arcTo(x, y, x + w, y, r)
  ctx.closePath()
}

// ============== 选中节点：清理波纹/分数 ==============
function clearActiveExtras() {
  if (activeBeamScoreLabel) {
    scene?.remove(activeBeamScoreLabel)
    const m = activeBeamScoreLabel.material as THREE.SpriteMaterial
    if (m.map) m.map.dispose()
    m.dispose()
    activeBeamScoreLabel = null
  }
  if (activeBeamScoreRing) {
    scene?.remove(activeBeamScoreRing)
    activeBeamScoreRing.geometry.dispose()
    ;(activeBeamScoreRing.material as THREE.Material).dispose()
    activeBeamScoreRing = null
  }
}

// ============================================================
// === M5 新增：5 个新视觉特性的辅助函数 ===
// ============================================================

// ---- Feature (2) 网络延迟动画 ----
function spawnNetworkPulse(fromName: string, toName: string, color: number) {
  if (!scene) return
  const ea = nodeMarkers.get(fromName)
  const eb = nodeMarkers.get(toName)
  if (!ea || !eb) return

  const start = ea.pos.clone().multiplyScalar(1.05)
  const end = eb.pos.clone().multiplyScalar(1.05)
  const mid = start.clone().add(end).multiplyScalar(0.5)
  mid.normalize().multiplyScalar(EARTH_R * 1.35)
  const curve = new THREE.QuadraticBezierCurve3(start, mid, end)

  const ballGeo = new THREE.SphereGeometry(0.04, 12, 12)
  const ballMat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: 1.0,
    blending: THREE.AdditiveBlending,
    depthWrite: false
  })
  const ball = new THREE.Mesh(ballGeo, ballMat)
  ball.position.copy(start)
  scene.add(ball)

  const trailPositions = new Float32Array(TRAIL_LEN * 3)
  for (let i = 0; i < TRAIL_LEN; i++) {
    trailPositions[i * 3] = start.x
    trailPositions[i * 3 + 1] = start.y
    trailPositions[i * 3 + 2] = start.z
  }
  const trailGeo = new THREE.BufferGeometry()
  trailGeo.setAttribute('position', new THREE.BufferAttribute(trailPositions, 3))
  const trailMat = new THREE.PointsMaterial({
    color,
    size: 0.12,
    transparent: true,
    opacity: 0.85,
    blending: THREE.AdditiveBlending,
    depthWrite: false,
    sizeAttenuation: true
  })
  const trail = new THREE.Points(trailGeo, trailMat)
  scene.add(trail)

  networkPulses.push({
    curve, ball, ballMat,
    trail, trailPositions, trailGeo, trailMat,
    born: clock.getElapsedTime(),
    life: NETWORK_PULSE_LIFE,
    fromPos: start.clone(),
    toPos: end.clone(),
    color,
    history: Array.from({ length: TRAIL_LEN }, () => start.clone())
  })
}

// ---- Feature (4) 调度热力图 ----
function createHeatmapLayer() {
  if (!scene) return
  const shellGeo = new THREE.SphereGeometry(EARTH_R * 1.001, 64, 64)
  const shellMat = new THREE.MeshBasicMaterial({
    color: 0x1e293b,
    transparent: true,
    opacity: 0.15,
    side: THREE.FrontSide,
    depthWrite: false
  })
  heatmapShell = new THREE.Mesh(shellGeo, shellMat)
  scene.add(heatmapShell)
}

function makeSpotTexture(color: number): THREE.Texture {
  const c = document.createElement('canvas')
  c.width = c.height = 128
  const ctx = c.getContext('2d')!
  const grd = ctx.createRadialGradient(64, 64, 0, 64, 64, 64)
  grd.addColorStop(0,   `rgba(${hexToRgb(color)},0.8)`)
  grd.addColorStop(0.4, `rgba(${hexToRgb(color)},0.35)`)
  grd.addColorStop(1,   `rgba(${hexToRgb(color)},0)`)
  ctx.fillStyle = grd
  ctx.fillRect(0, 0, 128, 128)
  return new THREE.CanvasTexture(c)
}

function createHeatSpot(name: string, pos: THREE.Vector3, color: number) {
  if (!scene) return
  const lowSatColor = desaturate(color, 0.6)
  const tex = makeSpotTexture(lowSatColor)
  const mat = new THREE.SpriteMaterial({
    map: tex,
    transparent: true,
    depthWrite: false,
    blending: THREE.AdditiveBlending,
    opacity: 0
  })
  const sprite = new THREE.Sprite(mat)
  sprite.scale.set(1.2, 1.2, 1)
  sprite.position.copy(pos.clone().multiplyScalar(1.002))
  scene.add(sprite)
  heatSpots.set(name, { sprite, mat, pos: pos.clone(), baseOpacity: 0.5 })
}

function removeHeatSpot(name: string) {
  const spot = heatSpots.get(name)
  if (!spot) return
  scene?.remove(spot.sprite)
  spot.mat.map?.dispose()
  spot.mat.dispose()
  heatSpots.delete(name)
}

// HSL 去饱和（mult=0..1），返回 hex 数字
function desaturate(hex: number, mult: number): number {
  const r = ((hex >> 16) & 255) / 255
  const g = ((hex >> 8) & 255) / 255
  const b = (hex & 255) / 255
  const max = Math.max(r, g, b), min = Math.min(r, g, b)
  let h = 0, s = 0, l = (max + min) / 2
  if (max !== min) {
    const d = max - min
    s = l > 0.5 ? d / (2 - max - min) : d / (max + min)
    if (max === r) h = ((g - b) / d + (g < b ? 6 : 0))
    else if (max === g) h = ((b - r) / d + 2)
    else h = ((r - g) / d + 4)
    h /= 6
  }
  s *= mult
  let rr = 0, gg = 0, bb = 0
  if (s === 0) {
    rr = gg = bb = l
  } else {
    const q = l < 0.5 ? l * (1 + s) : l + s - l * s
    const p = 2 * l - q
    function tk(t: number): number {
      let tt = t
      if (tt < 0) tt += 1
      if (tt > 1) tt -= 1
      if (tt < 1 / 6) return p + (q - p) * 6 * tt
      if (tt < 1 / 2) return q
      if (tt < 2 / 3) return p + (q - p) * (2 / 3 - tt) * 6
      return p
    }
    rr = tk(h + 1 / 3)
    gg = tk(h)
    bb = tk(h - 1 / 3)
  }
  const R = Math.round(rr * 255), G = Math.round(gg * 255), B = Math.round(bb * 255)
  return (R << 16) | (G << 8) | B
}

// ---- Feature (5) 镜头星光晕 ----
function makeLensFlareTexture(): THREE.Texture {
  const c = document.createElement('canvas')
  c.width = c.height = 128
  const ctx = c.getContext('2d')!
  const grd = ctx.createRadialGradient(64, 64, 0, 64, 64, 64)
  grd.addColorStop(0, 'rgba(255,255,255,1)')
  grd.addColorStop(0.3, 'rgba(255,255,255,0.4)')
  grd.addColorStop(1, 'rgba(255,255,255,0)')
  ctx.fillStyle = grd
  ctx.fillRect(0, 0, 128, 128)
  return new THREE.CanvasTexture(c)
}

function createLensFlares() {
  if (!camera) return
  const sizes = [1.5, 0.8, 0.4]
  const offsets = [
    new THREE.Vector3(0.1, 0.05, -1),
    new THREE.Vector3(-0.4, -0.3, -1),
    new THREE.Vector3(0.5, -0.2, -1)
  ]
  for (let i = 0; i < 3; i++) {
    const tex = makeLensFlareTexture()
    const mat = new THREE.SpriteMaterial({
      map: tex,
      transparent: true,
      depthWrite: false,
      depthTest: false,
      blending: THREE.AdditiveBlending,
      opacity: 0.5
    })
    const sprite = new THREE.Sprite(mat)
    sprite.scale.set(sizes[i], sizes[i], 1)
    camera.add(sprite)
    sprite.position.copy(offsets[i])
    lensFlares.push(sprite)
    lensFlareMats.push(mat)
  }
  scene!.add(camera)
}

function disposeNetworkPulse(np: NetworkPulse) {
  scene?.remove(np.ball)
  scene?.remove(np.trail)
  np.ball.geometry.dispose()
  np.ballMat.dispose()
  np.trailGeo.dispose()
  np.trailMat.dispose()
}

// ============== 初始化 ==============
function init() {
  if (!containerRef.value || !canvasRef.value) return
  const w = containerRef.value.clientWidth
  const h = containerRef.value.clientHeight

  scene = new THREE.Scene()
  scene.background = new THREE.Color(0x020514)
  scene.fog = new THREE.FogExp2(0x020514, 0.012)

  camera = new THREE.PerspectiveCamera(45, w / h, 0.1, 200)
  applyCamera()

  renderer = new THREE.WebGLRenderer({
    canvas: canvasRef.value,
    antialias: true,
    alpha: false
  })
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))
  renderer.setSize(w, h, false)

  // 灯光
  scene.add(new THREE.AmbientLight(0x445566, 1.1))
  const sun = new THREE.DirectionalLight(0xffffff, 1.8)
  sun.position.set(8, 5, 6)
  scene.add(sun)
  const fill = new THREE.DirectionalLight(0x6090ff, 0.6)
  fill.position.set(-6, 2, -8)
  scene.add(fill)

  // 星空
  scene.add(createStarField())

  // 流星雨
  meteorShower = createMeteorShower()
  meteorShower.forEach(m => scene!.add(m.points))

  // 地球
  const earthData = createEarth()
  earthGroup = earthData.group
  earth = earthData.earth
  scene.add(earthGroup)

  // 调度中心
  schedulerGroup = createScheduler()
  const schedPos = latLngToVec3(SCHEDULER_LAT, SCHEDULER_LNG, EARTH_R)
  schedulerGroup.position.copy(schedPos)
  schedulerGroup.lookAt(schedPos.clone().multiplyScalar(2))
  scene.add(schedulerGroup)
  // M5 新增：缓存调度器世界坐标 + 引用增强 mesh
  schedulerCenterWorld.copy(schedPos)
  schedulerPyramid  = (schedulerGroup as any).__core     || null
  schedulerBeam     = (schedulerGroup as any).__beam     || null
  schedulerFollowRing = (schedulerGroup as any).__followRing || null

  // M5 新增：调度热力图层（半透明球壳 + radial gradient spot sprites）
  createHeatmapLayer()

  // M5 新增：镜头星光晕（挂在 camera 上）
  createLensFlares()

  // 节点
  updateAgents()

  // 事件
  const dom = canvasRef.value
  dom.addEventListener('mousedown', onMouseDown)
  dom.addEventListener('mouseup', onMouseUp)
  dom.addEventListener('mouseleave', onMouseUp)
  dom.addEventListener('mousemove', onMouseMove)
  dom.addEventListener('wheel', onWheel, { passive: true })
  dom.addEventListener('click', onClick)
  dom.addEventListener('touchstart', onTouchStart, { passive: false })
  dom.addEventListener('touchmove', onTouchMove, { passive: false })
  dom.addEventListener('touchend', onTouchEnd)
  window.addEventListener('resize', onResize)

  animate()
}

// ============== 节点同步 ==============
function updateAgents() {
  if (!scene) return
  const present = new Set<string>()
  for (const m of props.agents) {
    present.add(m.name)
    const pos = latLngToVec3(m.lat, m.lng, EARTH_R)
    let entry = nodeMarkers.get(m.name)
    if (!entry) {
      const built = createNodeMarker(m)
      nodeMarkers.set(m.name, built)
      scene.add(built.group)
      entry = built
      // M5 新增：为新节点创建热力 spot sprite
      const color = REGION_COLORS[m.region] ?? REGION_COLORS.unknown
      createHeatSpot(m.name, pos, color)
    }
    const normal = pos.clone().normalize()
    const height = 0.4 + (m.cpu_percent / 100) * 2.2
    const center = pos.clone().add(normal.clone().multiplyScalar(height / 2))
    entry.bar.position.copy(center)
    entry.bar.quaternion.setFromUnitVectors(new THREE.Vector3(0, 1, 0), normal)
    const basePos = pos.clone().add(normal.clone().multiplyScalar(0.04))
    entry.glow.position.copy(basePos)
    entry.ring1.position.copy(basePos)
    entry.ring2.position.copy(basePos)
    entry.pulse.position.copy(basePos)
    // M5 新增：光环位置（平躺在节点上方）
    entry.halo.position.copy(basePos)
    entry.pos.copy(pos)
    const color = REGION_COLORS[m.region] ?? REGION_COLORS.unknown
    ;(entry.bar.material as THREE.MeshBasicMaterial).color.setHex(color)
    ;(entry.ring1.material as THREE.MeshBasicMaterial).color.setHex(color)
    ;(entry.ring2.material as THREE.MeshBasicMaterial).color.setHex(color)
    ;(entry.haloMat.color as THREE.Color).setHex(color)
    // M5 新增：同步 heat spot 位置
    const spot = heatSpots.get(m.name)
    if (spot) spot.pos.copy(pos)
  }
  // 清理消失的节点
  for (const [name, entry] of nodeMarkers) {
    if (!present.has(name)) {
      scene.remove(entry.group)
      if (entry.label && entry.label.parentNode) {
        entry.label.parentNode.removeChild(entry.label)
      }
      nodeMarkers.delete(name)
      // M5 新增：清理 heat spot
      removeHeatSpot(name)
    }
  }
}

// ============== 任务分发：光束 + 粒子 ==============
function setActiveNode(name: string | null | undefined) {
  // 飞行到节点位置（仅选中时）
  if (name) {
    const a = props.agents.find(x => x.name === name)
    if (a) flyToLatLng(a.lat, a.lng, 9)
  } else {
    flyToDefault()
  }

  // 清掉所有 beam + 粒子流
  for (const [, beam] of beams) {
    scene?.remove(beam)
    beam.geometry.dispose()
    ;(beam.material as THREE.Material).dispose()
  }
  beams.clear()
  for (const [, ps] of particleStreams) {
    scene?.remove(ps.points)
    ps.geometry.dispose()
    ps.material.dispose()
  }
  particleStreams.clear()
  activeBeam = null
  // 清掉旧分数标签 / 圆环
  clearActiveExtras()

  if (!name || !scene) return
  const entry = nodeMarkers.get(name)
  if (!entry) return
  const schedPos = latLngToVec3(SCHEDULER_LAT, SCHEDULER_LNG, EARTH_R)
  const start = schedPos.clone().multiplyScalar(1.08)
  const end = entry.pos.clone().multiplyScalar(1.08)
  const color = REGION_COLORS[entry.bar.material ?
    Object.keys(REGION_COLORS).find(k => (REGION_COLORS as any)[k] === (entry.bar.material as THREE.MeshBasicMaterial).color.getHex()) || 'unknown'
    : 'unknown'] ?? 0x60a5fa

  // 弧线（粗）
  const mid = start.clone().add(end).multiplyScalar(0.5)
  mid.normalize().multiplyScalar(EARTH_R * 1.55)
  const curve = new THREE.QuadraticBezierCurve3(start, mid, end)
  const pts = curve.getPoints(80)
  const geo = new THREE.BufferGeometry().setFromPoints(pts)
  const mat = new THREE.LineBasicMaterial({
    color, transparent: true, opacity: 0.85
  })
  const line = new THREE.Line(geo, mat)
  scene.add(line)
  beams.set(name, line)
  activeBeam = { line, progress: 0, target: name }

  // 粒子流
  const stream = createParticleStream(start, end, color)
  scene.add(stream.points)
  particleStreams.set(name, stream)

  // ============ 选中节点的扩散波（2 圈同心环，1.5s 寿命）============
  spawnWaveRings(entry.pos, color)

  // ============ 调度评分：Sprite 标签 + 中段圆环 ============
  // 圆环放置在贝塞尔曲线中段（mid）
  const ringMesh = new THREE.Mesh(
    new THREE.RingGeometry(1.0, 1.12, 48),
    new THREE.MeshBasicMaterial({
      color,
      transparent: true,
      opacity: 0.8,
      side: THREE.DoubleSide,
      depthWrite: false,
      blending: THREE.AdditiveBlending
    })
  )
  ringMesh.position.copy(mid)
  // 让圆环始终朝向相机
  ringMesh.lookAt(camera!.position)
  ringMesh.scale.set(0.25, 0.25, 1)
  scene.add(ringMesh)
  activeBeamScoreRing = ringMesh

  // Sprite 标签：放在圆环上方略外
  const labelPos = mid.clone().normalize().multiplyScalar(mid.length() + 0.35)
  const { sprite: scoreSprite } = makeScoreSprite('--', color)
  scoreSprite.position.copy(labelPos)
  scoreSprite.lookAt(camera!.position)
  scene.add(scoreSprite)
  activeBeamScoreLabel = scoreSprite
}

// ============== 动画循环 ==============
function animate() {
  animId = requestAnimationFrame(animate)
  const t = clock.getElapsedTime()
  const dt = clock.getDelta()

  // 相机平滑插值（如果正在飞行）
  if (flyFrom && flyToPos) {
    const k = Math.min(1, (t - flyStart) / FLY_DURATION)
    // ease-in-out cubic
    const e = k < 0.5 ? 4 * k * k * k : 1 - Math.pow(-2 * k + 2, 3) / 2
    camTheta = flyFrom.theta + (flyToPos.theta - flyFrom.theta) * e
    camPhi = flyFrom.phi + (flyToPos.phi - flyFrom.phi) * e
    camDist = flyFrom.dist + (flyToPos.dist - flyFrom.dist) * e
    if (k >= 1) { flyFrom = null; flyToPos = null }
  } else {
    // 用户手动调整：让 camTarget* 跟随当前值（无飞行）
    camTargetTheta = camTheta
    camTargetPhi = camPhi
    camTargetDist = camDist
  }

  // 地球自转已禁用：节点 world 位置需稳定以便相机飞行
  // if (earthGroup) earthGroup.rotation.y += 0.0008

  // 调度器：核心脉动 + 多环反向旋转
  if (schedulerGroup) {
    schedulerGroup.rotation.z = t * 0.8
    const inner = schedulerGroup.children[1] as THREE.Mesh
    if (inner) {
      const s = 1 + Math.sin(t * 3) * 0.12
      inner.scale.set(s, s, 1)
    }
    for (let i = 2; i <= 4; i++) {
      const ring = schedulerGroup.children[i] as any
      if (ring && ring.__speed) {
        const ax = ring.__axis
        if (ax === 'x') ring.rotation.x += dt * ring.__speed
        else if (ax === 'y') ring.rotation.y += dt * ring.__speed
        else ring.rotation.z += dt * ring.__speed
      }
    }
    // M5 新增：八面体缓慢自转 + 光柱呼吸 + 跟随环自转
    if (schedulerPyramid) {
      schedulerPyramid.rotation.y = t * 0.6
      schedulerPyramid.rotation.x = Math.sin(t * 0.4) * 0.2
      const ps = 1 + Math.sin(t * 2) * 0.08
      schedulerPyramid.scale.set(ps, ps, ps)
    }
    if (schedulerBeam) {
      ;(schedulerBeam.material as THREE.MeshBasicMaterial).opacity = 0.4 + 0.25 * Math.sin(t * 2.5)
    }
    if (schedulerFollowRing) {
      schedulerFollowRing.rotation.z += dt * 0.9
    }
  }

  // 节点：环旋转 + 脉冲
  for (const [name, entry] of nodeMarkers) {
    entry.ring1.rotation.z += dt * 0.6
    entry.ring2.rotation.x += dt * 0.8
    const s = 1 + Math.sin(t * 2 + entry.pos.x) * 0.1
    entry.glow.scale.set(0.65 * s, 0.65 * s, 1)
    ;(entry.pulse.material as THREE.MeshBasicMaterial).opacity = 0.5 + 0.5 * Math.sin(t * 4)

    // M5 新增：节点光环脉冲（按 active_tasks）
    // active_tasks=0 → 静止 (scale=1.0)；每 +1 → 脉动幅度 +30%
    let activeTasks = 0
    const a = props.agents.find(x => x.name === name)
    if (a) activeTasks = a.active_tasks || 0
    const amp = activeTasks * 0.05
    const haloScale = 1.0 + Math.sin(t * 3) * amp
    entry.halo.scale.set(haloScale, haloScale, 1)
    // 透明度基础 0.4-0.8：active_tasks 越多越亮
    let haloOp = 0.4 + Math.min(1, activeTasks * 0.1) * 0.4
    // active_tasks >= 1 时额外脉动 +30%
    if (activeTasks > 0) {
      haloOp *= 1 + 0.3 * activeTasks * (0.5 + 0.5 * Math.sin(t * 4))
      haloOp = Math.min(0.9, haloOp)
    }
    entry.haloMat.opacity = haloOp
  }

  // 选中节点光束透明度脉动
  if (activeBeam) {
    activeBeam.progress = Math.min(1, activeBeam.progress + 0.015)
    ;(activeBeam.line.material as THREE.LineBasicMaterial).opacity =
      0.5 + 0.5 * (1 - Math.abs(activeBeam.progress - 0.5) * 2)
  }

  // 粒子流动
  for (const [, ps] of particleStreams) {
    ps.offset = (ps.offset + dt * 0.5) % 1
    const positions = ps.geometry.attributes.position.array as Float32Array
    for (let i = 0; i < positions.length / 3; i++) {
      const t2 = ((i / (positions.length / 3)) + ps.offset) % 1
      const p = ps.curve.getPoint(t2)
      positions[i * 3] = p.x
      positions[i * 3 + 1] = p.y
      positions[i * 3 + 2] = p.z
    }
    ps.geometry.attributes.position.needsUpdate = true
  }

  // ============ 流星雨：向下移动，超出地球半径后 reset ============
  for (const m of meteorShower) {
    const p = m.points.position
    p.x += m.vel.x * dt
    p.y += m.vel.y * dt
    p.z += m.vel.z * dt
    // 距离原点 < 地球半径*0.85 → 视为穿入地表 → reset 顶部
    const dist = p.length()
    if (dist < EARTH_R * 0.85 || p.y < -10) {
      p.x = (Math.random() - 0.5) * 100
      p.y = 30 + Math.random() * 30
      p.z = (Math.random() - 0.5) * 100
      m.vel.set(
        (Math.random() - 0.5) * 1.2,
        -(2.5 + Math.random() * 3.0),
        (Math.random() - 0.5) * 1.2
      )
    }
  }

  // ============ 节点扩散波：环随时间扩大，透明度 0.8→0 ============
  for (let i = waveRings.length - 1; i >= 0; i--) {
    const w = waveRings[i]
    const age = t - w.born
    if (age >= w.life) {
      scene!.remove(w.mesh)
      w.mesh.geometry.dispose()
      ;(w.mesh.material as THREE.Material).dispose()
      waveRings.splice(i, 1)
      continue
    }
    const k = age / w.life           // 0 → 1
    // 半径从 baseR 扩到 baseR*3.5
    const r = w.baseR + (w.baseR * 2.5) * k
    w.mesh.scale.set(r, r, 1)
    // 透明度 0.8 → 0
    ;(w.mesh.material as THREE.MeshBasicMaterial).opacity = 0.8 * (1 - k)
  }

  // ============ 节点间数据流动：脉冲线透明度 0→0.5→0，2s 寿命 ============
  for (let i = interPulses.length - 1; i >= 0; i--) {
    const ip = interPulses[i]
    const age = t - ip.born
    if (age >= ip.life) {
      scene!.remove(ip.line)
      ip.line.geometry.dispose()
      ip.mat.dispose()
      interPulses.splice(i, 1)
      continue
    }
    const k = age / ip.life          // 0 → 1
    // 三角脉冲：0 → 0.5 → 0
    ip.mat.opacity = 0.5 * (1 - Math.abs(k * 2 - 1))
  }
  // 每 0.6s 尝试生成一条新脉冲线（需要至少 2 个节点）
  if (t >= nextInterPulse && nodeMarkers.size >= 2) {
    nextInterPulse = t + 0.6
    spawnInterPulse()
  }

  // ============ M5 Feature (2) 网络延迟动画：1.5s 后销毁 ============
  for (let i = networkPulses.length - 1; i >= 0; i--) {
    const np = networkPulses[i]
    const age = t - np.born
    if (age >= np.life) {
      scene!.remove(np.ball)
      scene!.remove(np.trail)
      np.ball.geometry.dispose()
      np.ballMat.dispose()
      np.trailGeo.dispose()
      np.trailMat.dispose()
      networkPulses.splice(i, 1)
      continue
    }
    const k = age / np.life   // 0 → 1
    const eased = k           // 线性即可
    const pt = np.curve.getPoint(eased)
    np.ball.position.copy(pt)
    // trail：把当前点 push 到 history 头部，pop 尾部
    np.history.unshift(pt.clone())
    if (np.history.length > TRAIL_LEN) np.history.length = TRAIL_LEN
    for (let j = 0; j < TRAIL_LEN; j++) {
      const p = np.history[j] || pt
      np.trailPositions[j * 3] = p.x
      np.trailPositions[j * 3 + 1] = p.y
      np.trailPositions[j * 3 + 2] = p.z
    }
    np.trailGeo.attributes.position.needsUpdate = true
    // trail 透明度 0.85 → 0.1
    np.trailMat.opacity = 0.85 * (1 - k * 0.9)
    // ball 透明度 1 → 0
    np.ballMat.opacity = 1 - k
  }

  // ============ M5 Feature (4) 热力 spot：透明度按 active_tasks 变化 ============
  for (const [name, spot] of heatSpots) {
    const a = props.agents.find(x => x.name === name)
    const activeTasks = a ? (a.active_tasks || 0) : 0
    // active_tasks=0 → 全透明；active_tasks=5+ → 50%
    const op = spot.baseOpacity * Math.min(1, activeTasks / 10)
    spot.mat.opacity = op
    // 让 spot 缓慢呼吸
    spot.sprite.scale.set(
      1.2 * (1 + 0.05 * Math.sin(t * 1.5 + name.length)),
      1.2 * (1 + 0.05 * Math.sin(t * 1.5 + name.length)),
      1
    )
  }

  // ============ M5 Feature (5) 镜头星光晕：基于相机距离调整透明度 ============
  // 相机近时亮（dist 7），远时透明（dist 28）
  if (camera && lensFlareMats.length === 3) {
    const d = camera.position.length()
    // 归一化：d ∈ [7, 28] → intensity ∈ [1, 0]
    const intensity = Math.max(0, Math.min(1, (28 - d) / 21))
    lensFlareMats[0].opacity = 0.7 * intensity
    lensFlareMats[1].opacity = 0.5 * intensity
    lensFlareMats[2].opacity = 0.3 * intensity
  }

  // ============ 选中节点：调度评分实时更新（标签 + 中段圆环） ============
  if (activeBeamScoreLabel && activeBeamScoreRing && activeBeam) {
    // 评分模拟：基于时间脉动 + 节点 CPU 反比（CPU 越低分越高）
    const a = props.agents.find(x => x.name === activeBeam!.target)
    if (a) {
      const base = 100 - a.cpu_percent * 0.6 - a.mem_percent * 0.2
      const noise = Math.sin(t * 4) * 3 + Math.sin(t * 1.3) * 2
      activeBeamScore = Math.max(0, Math.min(100, base + noise))
      // 更新 Sprite 文字
      const txt = activeBeamScore.toFixed(1)
      const c = (activeBeamScoreLabel.material as THREE.SpriteMaterial).map as any
      if (c && c.__updateText) c.__updateText(txt)
      // 圆环：根据分数缩放（分数越大环越大）+ 自旋
      const s = 0.18 + (activeBeamScore / 100) * 0.35
      activeBeamScoreRing.scale.set(s, s, 1)
      activeBeamScoreRing.rotation.z += dt * 1.5
      // 透明度随分数脉动
      const mat = activeBeamScoreRing.material as THREE.MeshBasicMaterial
      mat.opacity = 0.6 + 0.4 * Math.sin(t * 3)
    }
  }

  // FPS
  frameCount++
  if (t - lastFpsTime > 0.5) {
    fps.value = Math.round(frameCount / (t - lastFpsTime))
    frameCount = 0
    lastFpsTime = t
  }

  // 更新相机信息
  camInfo.value = `θ${(camTheta * 180 / Math.PI).toFixed(0)}° φ${(camPhi * 180 / Math.PI).toFixed(0)}° r${camDist.toFixed(1)}`

  renderer!.render(scene!, camera!)
}

// ============== 相机飞行 ==============
// 地球整体旋转的 Y 角度（让中国面向相机）
// 由于节点位于 earthGroup 内，需补偿 group 旋转
function getEffectiveNodeTheta(lat: number, lng: number): number {
  // earthGroup.rotation.y 是动态的，初始值让北京在前方
  // 相机 theta 也是同样基线；这里直接用 lng+180 转弧度
  return (lng + 180) * Math.PI / 180
}

function flyToLatLng(lat: number, lng: number, dist = 9) {
  // 目标：相机在节点正前方，phi 略高俯瞰
  const targetTheta = getEffectiveNodeTheta(lat, lng)
  const targetPhi = Math.PI / 2.6  // 略低于水平（看下去）
  const targetDist = dist
  flyFrom = { theta: camTheta, phi: camPhi, dist: camDist }
  flyToPos = { theta: targetTheta, phi: targetPhi, dist: targetDist }
  flyStart = clock.getElapsedTime()
}

function flyToDefault() {
  flyFrom = { theta: camTheta, phi: camPhi, dist: camDist }
  flyToPos = { theta: CAM_DEFAULT.theta, phi: CAM_DEFAULT.phi, dist: CAM_DEFAULT.dist }
  flyStart = clock.getElapsedTime()
}



// ============ M7 边缘计算 3D 演示增强 ============

/**
 * 视角预设：'globe' | 'china' | 'follow'
 */
let activeViewPreset: 'globe' | 'china' | 'follow' = 'china'
function flyToPreset(preset: 'globe' | 'china' | 'follow') {
  activeViewPreset = preset
  if (preset === 'globe') flyToDefault()
  else if (preset === 'china') flyToLatLng(35, 105, 5.5)
  // 'follow' 由 setFollowNode 处理
}

/**
 * 跟随指定节点（OrbitControls.target = 节点位置）
 */
let followNodeName: string | null = null
function setFollowNode(name: string | null) {
  followNodeName = name
  if (name) {
    const a = props.agents.find(x => x.name === name)
    if (a) flyToLatLng(a.lat, a.lng, 4)
  }
}

/**
 * 调度飞行：从调度中心 → 节点的大圆弧粒子流
 * kind: dispatch(任务下发)/report(完成上报)/retry(重试)
 */
function scheduleFlightFromScheduler(toName: string, color = 0x60a5fa, kind: 'dispatch' | 'report' | 'retry' = 'dispatch') {
  const a = props.agents.find(x => x.name === toName)
  if (!a) return
  // 调度中心位置（复用 createScheduler 中 lat=39.9, lng=116.4）
  const start = latLngToVec3(39.9, 116.4, EARTH_R)
  const end = latLngToVec3(a.lat, a.lng, EARTH_R)
  // 沿大圆弧 30 段，每段一个 Mesh
  const segs = 30
  const points: THREE.Vector3[] = []
  for (let i = 0; i <= segs; i++) {
    const t = i / segs
    // slerp
    const a1 = start.clone().normalize()
    const a2 = end.clone().normalize()
    const omega = Math.acos(Math.max(-1, Math.min(1, a1.dot(a2))))
    const sinO = Math.sin(omega) || 1e-6
    const s1 = Math.sin((1 - t) * omega) / sinO
    const s2 = Math.sin(t * omega) / sinO
    const v = a1.multiplyScalar(s1).add(a2.multiplyScalar(s2)).normalize().multiplyScalar(EARTH_R * 1.05)
    points.push(v)
  }
  const geo = new THREE.BufferGeometry().setFromPoints(points)
  const colorByKind = kind === 'dispatch' ? color : (kind === 'report' ? 0x10b981 : 0xef4444)
  const mat = new THREE.LineBasicMaterial({ color: colorByKind, transparent: true, opacity: 0.85, linewidth: 2 })
  const line = new THREE.Line(geo, mat)
  scene.add(line)
  // 沿线 1 个移动粒子
  const particleGeo = new THREE.SphereGeometry(0.04, 8, 8)
  const particleMat = new THREE.MeshBasicMaterial({ color: colorByKind, transparent: true, opacity: 1 })
  const particle = new THREE.Mesh(particleGeo, particleMat)
  scene.add(particle)
  const startTime = performance.now()
  const duration = 1200 // 1.2s
  const tick = () => {
    const elapsed = performance.now() - startTime
    const t = Math.min(1, elapsed / duration)
    // ease-out
    const te = 1 - Math.pow(1 - t, 2)
    const idx = Math.floor(te * (points.length - 1))
    particle.position.copy(points[idx])
    particleMat.opacity = 1 - t * 0.3
    if (t < 1) {
      requestAnimationFrame(tick)
    } else {
      scene.remove(line)
      scene.remove(particle)
      geo.dispose(); mat.dispose(); particleGeo.dispose(); particleMat.dispose()
    }
  }
  tick()
}

/**
 * 流量强度脉冲：节点周围 1-2 个扩散波纹
 */
function setTrafficPulse(name: string, intensity: number /* 0-100 */) {
  if (!nodeMarkers[name]) return
  const marker = nodeMarkers[name]
  // 颜色：低→绿 中→黄 高→红
  const color = intensity < 50 ? 0x10b981 : (intensity < 80 ? 0xf59e0b : 0xef4444)
  // 节点尺寸微调
  const baseScale = 1 + intensity / 100 * 0.6
  // 缩放整个 group（含光柱 + 光环）
  marker.group.scale.setScalar(baseScale)
  // 触发波纹（已有 spawnWaveRings）
  if (marker.pos) spawnWaveRings(marker.pos.clone(), color)
}

// 暴露给父组件的方法（通过 defineExpose）
defineExpose({
  flyToLatLng,
  flyToDefault,
  flyToNode: (name: string) => {
    const a = props.agents.find(x => x.name === name)
    if (a) flyToLatLng(a.lat, a.lng, 9)
  },
  // M5 新增：网络延迟动画（暴露给父组件实时调用）
  animateNetworkPulse: (fromName: string, toName: string, color: number = 0x60a5fa) => {
    spawnNetworkPulse(fromName, toName, color)
  },
  // M5 新增：手动触发一帧渲染（保留暴露接口）
  render: () => {
    if (renderer && scene && camera) renderer.render(scene, camera)
  },
  flyToPreset,
  setFollowNode,
  scheduleFlightFromScheduler,
  setTrafficPulse,
})

// ============== 事件 ==============
function applyCamera() {
  if (!camera) return
  camera.position.x = camDist * Math.sin(camPhi) * Math.cos(camTheta)
  camera.position.y = camDist * Math.cos(camPhi)
  camera.position.z = camDist * Math.sin(camPhi) * Math.sin(camTheta)
  camera.lookAt(0, 0, 0)
}
function onMouseDown(e: MouseEvent) {
  mouseDown = true
  mouseX = e.clientX
  mouseY = e.clientY
}
function onMouseUp() { mouseDown = false }
function onMouseMove(e: MouseEvent) {
  if (!mouseDown) return
  const dx = e.clientX - mouseX
  const dy = e.clientY - mouseY
  mouseX = e.clientX
  mouseY = e.clientY
  camTheta -= dx * 0.005
  camPhi = Math.max(0.15, Math.min(Math.PI - 0.15, camPhi - dy * 0.005))
  applyCamera()
}
function onWheel(e: WheelEvent) {
  camDist = Math.max(7, Math.min(28, camDist + e.deltaY * 0.01))
  applyCamera()
}

// 点击检测（射线）
const raycaster = new THREE.Raycaster()
const mouseNDC = new THREE.Vector2()
function onClick(e: MouseEvent) {
  if (!canvasRef.value || !camera) return
  const rect = canvasRef.value.getBoundingClientRect()
  mouseNDC.x = ((e.clientX - rect.left) / rect.width) * 2 - 1
  mouseNDC.y = -((e.clientY - rect.top) / rect.height) * 2 + 1
  raycaster.setFromCamera(mouseNDC, camera)
  // 命中节点 pulse 球
  const targets: THREE.Object3D[] = []
  for (const e of nodeMarkers.values()) targets.push(e.pulse)
  const hits = raycaster.intersectObjects(targets, false)
  if (hits.length > 0) {
    const hit = hits[0].object
    for (const [name, entry] of nodeMarkers) {
      if (entry.pulse === hit) {
        emit('pick', name)
        return
      }
    }
  }
}

// 触屏支持
let touchStartX = 0, touchStartY = 0, touchDist = 0
function onTouchStart(e: TouchEvent) {
  if (e.touches.length === 1) {
    mouseDown = true
    touchStartX = e.touches[0].clientX
    touchStartY = e.touches[0].clientY
  } else if (e.touches.length === 2) {
    touchDist = Math.hypot(
      e.touches[0].clientX - e.touches[1].clientX,
      e.touches[0].clientY - e.touches[1].clientY
    )
  }
}
function onTouchMove(e: TouchEvent) {
  e.preventDefault()
  if (e.touches.length === 1 && mouseDown) {
    const dx = e.touches[0].clientX - touchStartX
    const dy = e.touches[0].clientY - touchStartY
    touchStartX = e.touches[0].clientX
    touchStartY = e.touches[0].clientY
    camTheta -= dx * 0.005
    camPhi = Math.max(0.15, Math.min(Math.PI - 0.15, camPhi - dy * 0.005))
    applyCamera()
  } else if (e.touches.length === 2) {
    const newDist = Math.hypot(
      e.touches[0].clientX - e.touches[1].clientX,
      e.touches[0].clientY - e.touches[1].clientY
    )
    camDist = Math.max(7, Math.min(28, camDist - (newDist - touchDist) * 0.02))
    touchDist = newDist
    applyCamera()
  }
}
function onTouchEnd() { mouseDown = false }

function onResize() {
  if (!containerRef.value || !renderer || !camera) return
  const w = containerRef.value.clientWidth
  const h = containerRef.value.clientHeight
  renderer.setSize(w, h, false)
  camera.aspect = w / h
  camera.updateProjectionMatrix()
}

// ============== 监听 ==============
watch(() => props.agents, updateAgents, { deep: true })
watch(() => props.activeNodeName, (v) => setActiveNode(v))

onMounted(() => {
  init()
  updateAgents()
})
onBeforeUnmount(() => {
  if (animId) cancelAnimationFrame(animId)
  window.removeEventListener('resize', onResize)
  // 清理流星雨
  for (const m of meteorShower) {
    scene?.remove(m.points)
    m.geometry.dispose()
    ;(m.points.material as THREE.Material).dispose()
  }
  meteorShower = []
  // 清理扩散波
  for (const w of waveRings) {
    scene?.remove(w.mesh)
    w.mesh.geometry.dispose()
    ;(w.mesh.material as THREE.Material).dispose()
  }
  waveRings.length = 0
  // 清理节点间脉冲
  for (const ip of interPulses) {
    scene?.remove(ip.line)
    ip.line.geometry.dispose()
    ip.mat.dispose()
  }
  interPulses.length = 0
  // 清理分数标签/圆环
  clearActiveExtras()

  // ============ M5 清理 ============
  // 网络延迟动画
  for (const np of networkPulses) disposeNetworkPulse(np)
  networkPulses.length = 0
  // 热力 spot + 球壳
  for (const name of Array.from(heatSpots.keys())) removeHeatSpot(name)
  if (heatmapShell) {
    scene?.remove(heatmapShell)
    heatmapShell.geometry.dispose()
    ;(heatmapShell.material as THREE.Material).dispose()
    heatmapShell = null
  }
  // 镜头光晕（从 camera 上移除）
  for (let i = 0; i < lensFlares.length; i++) {
    camera?.remove(lensFlares[i])
    lensFlareMats[i].map?.dispose()
    lensFlareMats[i].dispose()
  }
  lensFlares.length = 0
  lensFlareMats.length = 0
  // M5 调度器增强 mesh（属于 schedulerGroup children，schedulerGroup remove 时一并清理，但 dispose 需单独做）
  if (schedulerBeam) {
    schedulerBeam.geometry.dispose()
    ;(schedulerBeam.material as THREE.Material).dispose()
  }
  if (schedulerFollowRing) {
    schedulerFollowRing.geometry.dispose()
    ;(schedulerFollowRing.material as THREE.Material).dispose()
  }
  schedulerPyramid = null
  schedulerBeam = null
  schedulerFollowRing = null
  // 节点 halo（在 updateAgents remove entry 时已随 group remove，halo mesh 自身已 attach 到 group → 跟随 group dispose）
  // 但每个 halo 是独立 mesh，作为 group children 会在 scene.remove 时被丢弃，材质/几何需单独 dispose
  for (const entry of nodeMarkers.values()) {
    entry.halo.geometry.dispose()
    entry.haloMat.dispose()
  }

  renderer?.dispose()
})
</script>

<style scoped>
.three-container {
  position: relative;
  width: 100%;
  height: 100%;
  min-height: 560px;
  border-radius: 12px;
  overflow: hidden;
  background: #020514;
  cursor: grab;
  border: 1px solid #1e293b;
}
.three-container:active { cursor: grabbing; }
.three-container canvas {
  display: block;
  width: 100% !important;
  height: 100% !important;
}

.hud-overlay {
  position: absolute;
  inset: 0;
  pointer-events: none;
  font-family: ui-monospace, 'SF Mono', Menlo, Consolas, monospace;
  font-size: 11px;
  color: #93c5fd;
  letter-spacing: 0.05em;
  text-transform: uppercase;
}
.hud-tl {
  position: absolute;
  top: 16px;
  left: 16px;
}
.hud-title {
  font-size: 14px;
  font-weight: 700;
  color: #f8fafc;
  text-shadow: 0 0 8px rgba(96, 165, 250, 0.5);
}
.hud-sub {
  font-size: 10px;
  color: #60a5fa;
  margin-top: 2px;
  opacity: 0.8;
}
.hud-br {
  position: absolute;
  bottom: 16px;
  right: 16px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  text-align: right;
}
.hud-stat {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}
.hud-stat .label {
  color: #60a5fa;
  font-weight: 600;
}
.hud-stat .value {
  color: #f8fafc;
}
.hud-bl {
  position: absolute;
  bottom: 16px;
  left: 16px;
}
.focus-card {
  pointer-events: auto;
  background: rgba(15, 23, 42, 0.85);
  border: 1px solid #38bdf8;
  border-radius: 8px;
  padding: 12px 16px;
  min-width: 200px;
  backdrop-filter: blur(8px);
  box-shadow: 0 4px 20px rgba(56, 189, 248, 0.2);
}
.focus-name {
  font-size: 14px;
  font-weight: 700;
  color: #f8fafc;
  text-transform: none;
}
.focus-region {
  font-size: 11px;
  color: #94a3b8;
  text-transform: none;
  margin-top: 2px;
  margin-bottom: 8px;
}
.focus-metrics {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 4px 12px;
  font-size: 11px;
  text-transform: none;
  color: #cbd5e1;
}
.focus-metrics b {
  color: #38bdf8;
  font-weight: 700;
  margin-right: 4px;
}
.focus-coord {
  font-size: 10px;
  color: #94a3b8;
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid #334155;
  text-transform: none;
}
</style>

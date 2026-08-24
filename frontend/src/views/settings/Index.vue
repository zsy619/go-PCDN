<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { http } from '@/api/http'
import axios from 'axios'

const apiBase = ref<string>(import.meta.env.VITE_API_BASE || '/api')
const adminToken = ref<string>((window as any).__ADMIN_TOKEN__ || 'admin-demo-token')
const health = ref<{ ok: boolean } | null>(null)
const overview = ref<any>(null)

async function check() {
  try {
    health.value = await axios.get('/healthz').then(r => r.data)
    ElMessage.success('后端可达')
  } catch (e: any) {
    ElMessage.error('后端不可达：' + (e?.message || ''))
  }
}

async function refresh() {
  try {
    overview.value = await http.get('/stats/overview')
  } catch {}
}

onMounted(() => { refresh() })
</script>

<template>
  <div>
    <el-card>
      <template #header><strong>系统设置</strong></template>
      <el-form label-width="160px" style="max-width: 600px">
        <el-form-item label="API Base">
          <el-input v-model="apiBase" placeholder="/api 或 http://127.0.0.1:8888/api" />
          <div class="muted">当前通过 Vite 代理转发到后端 {{ apiBase }}</div>
        </el-form-item>
        <el-form-item label="Admin Token">
          <el-input v-model="adminToken" />
          <div class="muted">运营端使用的 X-PCDN-Token 头</div>
        </el-form-item>
        <el-form-item>
          <el-button @click="check">健康检查</el-button>
          <el-button type="primary" @click="refresh">刷新概览</el-button>
        </el-form-item>
      </el-form>

      <div v-if="health">
        <el-tag v-if="health.ok" type="success">健康检查通过</el-tag>
        <el-tag v-else type="danger">健康检查失败</el-tag>
      </div>

      <div v-if="overview" class="overview">
        <h4>当前概览</h4>
        <pre>{{ JSON.stringify(overview, null, 2) }}</pre>
      </div>
    </el-card>

    <el-card class="mt">
      <template #header><strong>MVP 演进路线</strong></template>
      <ul>
        <li><b>M1（当前）</b>：控制面 API、内存 + BoltDB、最小调度器、Dashboard</li>
        <li><b>M2</b>：节点画像、动态打分、限速、Prometheus 监控</li>
        <li><b>M3</b>：多租户、计费、套餐、工单、SLA 看板</li>
      </ul>
    </el-card>

    <el-card class="mt">
      <template #header><strong>常见问题</strong></template>
      <details>
        <summary>Dashboard 显示空数据？</summary>
        <p>请确认已启动后端 <code>go run ./cmd/server</code>，并用 <code>cmd/agent</code> 注册至少一个节点。</p>
      </details>
      <details>
        <summary>如何调整调度策略？</summary>
        <p>编辑 <code>backend/internal/scheduler/scheduler.go</code> 中 <code>score()</code> 函数，调整各权重。</p>
      </details>
      <details>
        <summary>如何启用 BoltDB 持久化？</summary>
        <p>设置 <code>PCDN_STORE_PATH=/path/to/pcdn.bolt</code>，M1.5 计划实现 <code>store/bolt.go</code>。</p>
      </details>
    </el-card>
  </div>
</template>

<style scoped>
.mt { margin-top: 16px; }
.overview pre { background: #f3f4f6; padding: 12px; border-radius: 6px; overflow:auto; }
details { padding: 8px 0; border-bottom: 1px dashed #e5e7eb; }
</style>

<template>
  <div class="billing-page">
    <div class="header">
      <div>
        <h2>💰 商业化 · 计费账单 · M4</h2>
        <p class="subtitle">3 个租户 · 包月 + 流量 + P95 上行带宽 · 自动折扣</p>
      </div>
      <div class="header-right">
        <el-tag type="success" effect="dark" round>● {{ bills.length }} bills</el-tag>
        <el-button size="small" type="primary" :loading="loading" @click="refreshAll">🔄 刷新</el-button>
      </div>
    </div>

    <el-row :gutter="14">
      <el-col :span="16">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>📊 租户用量（实时）</span>
              <span class="hint">基于 pref_region 匹配</span>
            </div>
          </template>
          <el-table :data="usage" stripe v-loading="loading">
            <el-table-column prop="tenant_name" label="租户" width="120">
              <template #default="{ row }">
                <strong>{{ row.tenant_name }}</strong>
                <div class="muted-small">{{ row.tenant_id }}</div>
              </template>
            </el-table-column>
            <el-table-column label="区域" width="80">
              <template #default="{ row }">
                <el-tag size="small" effect="plain">{{ row.region }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="流量" width="110">
              <template #default="{ row }">{{ row.served_gb.toFixed(2) }} GB</template>
            </el-table-column>
            <el-table-column label="任务" width="100">
              <template #default="{ row }">
                {{ row.tasks_succeeded }} / {{ row.tasks_total }}
              </template>
            </el-table-column>
            <el-table-column label="成功率" width="120">
              <template #default="{ row }">
                <el-progress :percentage="row.success_rate" :stroke-width="6" :show-text="false" :color="row.success_rate >= 95 ? '#10b981' : '#f59e0b'" />
                <span class="mono-small">{{ row.success_rate.toFixed(1) }}%</span>
              </template>
            </el-table-column>
            <el-table-column label="带宽" width="100">
              <template #default="{ row }">{{ row.avg_bandwidth_mbps.toFixed(1) }} Mbps</template>
            </el-table-column>
            <el-table-column label="估算月费">
              <template #default="{ row }">
                <strong style="color:#0f172a">¥ {{ estimatedMonthCost(row).toFixed(2) }}</strong>
              </template>
            </el-table-column>
          </el-table>
        </el-card>

        <el-card shadow="hover" class="mt-14">
          <template #header>
            <div class="card-header">
              <span>📜 当月账单（{{ period }}）</span>
              <span class="hint">自动生成明细 + 折扣</span>
            </div>
          </template>
          <el-table :data="bills" stripe v-loading="loading" :show-summary="true" sum-text="合计">
            <el-table-column prop="tenant_name" label="租户" width="120" />
            <el-table-column label="明细" type="expand">
              <template #default="{ row }">
                <div class="bill-detail">
                  <el-table :data="row.items" size="small">
                    <el-table-column prop="kind" label="类型" width="110">
                      <template #default="{ row: it }">
                        <el-tag size="small" :type="kindTagType(it.kind)">{{ kindLabel(it.kind) }}</el-tag>
                      </template>
                    </el-table-column>
                    <el-table-column prop="description" label="描述" />
                    <el-table-column label="数量">
                      <template #default="{ row: it }">{{ it.quantity.toFixed(2) }}</template>
                    </el-table-column>
                    <el-table-column label="单价">
                      <template #default="{ row: it }">¥ {{ it.unit_price.toFixed(2) }}</template>
                    </el-table-column>
                    <el-table-column label="金额">
                      <template #default="{ row: it }">
                        <strong>¥ {{ it.amount.toFixed(2) }}</strong>
                      </template>
                    </el-table-column>
                  </el-table>
                  <div class="bill-foot">
                    <span>小计：¥ {{ row.subtotal.toFixed(2) }}</span>
                    <span v-if="row.discount > 0" style="color:#10b981">折扣：-¥ {{ row.discount.toFixed(2) }}（SLA > 95%）</span>
                    <strong style="color:#ef4444">合计：¥ {{ row.total.toFixed(2) }}</strong>
                  </div>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="小计">
              <template #default="{ row }">¥ {{ row.subtotal.toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="折扣" width="80">
              <template #default="{ row }">
                <span v-if="row.discount > 0" style="color:#10b981">-¥ {{ row.discount.toFixed(2) }}</span>
                <span v-else class="muted">—</span>
              </template>
            </el-table-column>
            <el-table-column label="总计" width="120">
              <template #default="{ row }">
                <strong style="color:#ef4444;font-size:14px">¥ {{ row.total.toFixed(2) }}</strong>
              </template>
            </el-table-column>
          </el-table>
          <div class="bill-total">
            <span class="muted">平台当月收入</span>
            <strong>¥ {{ platformRevenue.toFixed(2) }}</strong>
          </div>
        </el-card>
      </el-col>

      <el-col :span="8">
        <el-card shadow="hover">
          <template #header><span>🏢 租户列表</span></template>
          <div v-for="t in tenants" :key="t.id" class="tenant-card">
            <div class="t-head">
              <strong>{{ t.name }}</strong>
              <el-tag size="small" :type="t.plan === 'enterprise' ? 'danger' : 'primary'">{{ t.plan }}</el-tag>
            </div>
            <div class="t-region">
              <span class="muted">区域：</span>{{ regionLabel(t.region) }}
            </div>
            <div class="t-prices">
              <div><span class="muted">包月</span><span>¥ {{ t.monthly_fee }}</span></div>
              <div><span class="muted">流量</span><span>¥ {{ t.per_gb_price }} /GB</span></div>
              <div><span class="muted">带宽</span><span>¥ {{ t.per_mbps_day }} /Mbps/天</span></div>
            </div>
          </div>
        </el-card>

        <el-card shadow="hover" class="mt-14">
          <template #header><span>💡 计费说明</span></template>
          <ul class="hint-list">
            <li><b>包月费</b>：固定基础费用，按套餐等级</li>
            <li><b>流量</b>：下行流量 × 单价 /GB</li>
            <li><b>P95 带宽</b>：上行带宽 × 天数（按 avg × 1.2 估算）</li>
            <li><b>折扣</b>：任务成功率 > 95% 时 5% 折扣</li>
            <li><b>区域匹配</b>：每个租户按 pref_region 归属</li>
          </ul>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { BillingApi } from '@/api/billing'
import { REGION_NAMES } from '@/utils/earth'
import type { Tenant, UsageStats, Bill } from '@/api/billing'

const tenants = ref<Tenant[]>([])
const usage = ref<UsageStats[]>([])
const bills = ref<Bill[]>([])
const loading = ref(false)
const period = computed(() => new Date().toISOString().slice(0, 7))

let timer: number | undefined

async function refreshAll() {
  loading.value = true
  try {
    const [t, u, b] = await Promise.all([BillingApi.tenants(), BillingApi.usage(), BillingApi.bills()])
    tenants.value = t; usage.value = u; bills.value = b
  } catch (e: any) {
    console.error(e)
  } finally { loading.value = false }
}

function estimatedMonthCost(u: UsageStats): number {
  const t = tenants.value.find(x => x.id === u.tenant_id)
  if (!t) return 0
  return t.monthly_fee + u.served_gb * t.per_gb_price + u.avg_bandwidth_mbps * 1.2 * t.per_mbps_day * 30
}

const platformRevenue = computed(() => bills.value.reduce((s, b) => s + b.total, 0))

function kindLabel(k: string): string {
  return { monthly: '包月', traffic: '流量', p95_bandwidth: 'P95带宽' }[k] || k
}
function kindTagType(k: string): 'info' | 'primary' | 'success' | 'warning' {
  return { monthly: 'info', traffic: 'success', p95_bandwidth: 'warning' }[k] as any || 'info'
}
function regionLabel(r: string): string { return REGION_NAMES[r] || r || '不限' }

onMounted(() => {
  refreshAll()
  timer = window.setInterval(refreshAll, 8000)
})
onBeforeUnmount(() => { if (timer) clearInterval(timer) })
</script>

<style scoped>
.billing-page { padding: 16px; }
.header { display: flex; justify-content: space-between; align-items: flex-end; margin-bottom: 14px; }
.header h2 { margin: 0 0 4px 0; }
.subtitle { margin: 0; color: #64748b; font-size: 12px; }
.header-right { display: flex; gap: 8px; align-items: center; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.hint { color: #94a3b8; font-size: 11px; font-weight: normal; }
.mt-14 { margin-top: 14px; }

.muted { color: #94a3b8; }
.muted-small { font-size: 10px; color: #94a3b8; }
.mono-small { font-family: ui-monospace, monospace; font-size: 11px; margin-left: 6px; }

.tenant-card { background: #f8fafc; border-radius: 6px; padding: 12px; margin-bottom: 10px; border: 1px solid #e2e8f0; }
.t-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 4px; }
.t-region { font-size: 11px; color: #64748b; margin-bottom: 6px; }
.t-prices { display: flex; flex-direction: column; gap: 4px; font-size: 11px; }
.t-prices > div { display: flex; justify-content: space-between; }
.t-prices > div > span:last-child { font-weight: 600; font-family: ui-monospace, monospace; }

.bill-detail { background: #f8fafc; padding: 10px; border-radius: 4px; margin: 4px 0; }
.bill-foot { display: flex; justify-content: flex-end; gap: 18px; padding: 8px 0 4px; border-top: 1px dashed #cbd5e1; margin-top: 6px; font-size: 13px; }

.bill-total { display: flex; justify-content: flex-end; gap: 18px; padding: 12px 0 0; margin-top: 8px; border-top: 2px solid #0f172a; font-size: 18px; }
.bill-total strong { color: #ef4444; }

.hint-list { margin: 0; padding-left: 18px; font-size: 12px; line-height: 1.8; color: #475569; }
</style>


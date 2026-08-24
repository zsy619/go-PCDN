<template>
  <div class="billing-page">
    <div class="header">
      <div>
        <h2>💰 商业化 · 计费账单 · M4</h2>
        <p class="subtitle">{{ tenants.length }} 个租户 · 包月 + 流量 + P95 上行带宽 · SLA 自动折扣</p>
      </div>
      <div class="header-right">
        <el-tag type="warning" effect="dark" round>● {{ pendingCount }} 待收</el-tag>
        <el-tag type="primary" effect="dark" round>¥ {{ totalRevenue.toFixed(0) }} 总应收</el-tag>
        <el-tag type="success" effect="dark" round>¥ {{ paidRevenue.toFixed(0) }} 已收</el-tag>
        <el-button size="small" type="primary" :loading="loading" @click="refreshAll">🔄 刷新</el-button>
        <el-button size="small" type="warning" @click="showSeed = true">🧪 注入测试</el-button>
      </div>
    </div>

    <el-row :gutter="14" class="mb-14">
      <el-col :span="6"><div class="metric-card"><div class="m-ico">🏢</div><div class="m-val">{{ tenants.length }}</div><div class="m-lbl">租户总数</div></div></el-col>
      <el-col :span="6"><div class="metric-card"><div class="m-ico">📊</div><div class="m-val">{{ totalGB.toFixed(1) }} GB</div><div class="m-lbl">累计流量</div></div></el-col>
      <el-col :span="6"><div class="metric-card"><div class="m-ico">📦</div><div class="m-val">{{ totalTasks }}</div><div class="m-lbl">总任务数</div></div></el-col>
      <el-col :span="6"><div class="metric-card"><div class="m-ico">💯</div><div class="m-val">{{ avgSLA.toFixed(1) }}%</div><div class="m-lbl">平均 SLA</div></div></el-col>
    </el-row>

    <el-tabs v-model="activeTab" type="border-card" class="main-tabs">
      <el-tab-pane label="🏢 租户管理" name="tenants">
        <el-row :gutter="14">
          <el-col :span="14">
            <el-card shadow="hover">
              <template #header>
                <div class="card-header">
                  <span>📋 租户列表（{{ tenants.length }}）</span>
                  <el-button size="small" type="primary" @click="openTenantForm()">+ 新增租户</el-button>
                </div>
              </template>
              <el-table :data="tenants" stripe v-loading="loading" @row-click="selectTenant">
                <el-table-column label="租户" width="180">
                  <template #default="{ row }">
                    <strong>{{ row.name }}</strong>
                    <div class="muted-small">{{ row.id }}</div>
                  </template>
                </el-table-column>
                <el-table-column label="地域" width="90">
                  <template #default="{ row }">
                    <el-tag size="small" :type="regionTagType(row.region) as any" effect="plain">{{ regionLabel(row.region) }}</el-tag>
                  </template>
                </el-table-column>
                <el-table-column label="套餐" width="80">
                  <template #default="{ row }">
                    <el-tag size="small" :type="planTagType(row.plan) as any">{{ row.plan }}</el-tag>
                  </template>
                </el-table-column>
                <el-table-column label="包月费" width="90">
                  <template #default="{ row }">¥ {{ row.monthly_fee.toFixed(0) }}</template>
                </el-table-column>
                <el-table-column label="¥/GB" width="70">
                  <template #default="{ row }">{{ row.per_gb_price.toFixed(2) }}</template>
                </el-table-column>
                <el-table-column label="¥/Mbps·天" width="100">
                  <template #default="{ row }">{{ row.per_mbps_day.toFixed(3) }}</template>
                </el-table-column>
                <el-table-column label="状态" width="80">
                  <template #default="{ row }">
                    <el-tag size="small" :type="row.active ? 'success' : 'info'" effect="plain">{{ row.active ? '启用' : '停用' }}</el-tag>
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="180">
                  <template #default="{ row }">
                    <el-button size="small" link type="primary" @click.stop="openTenantForm(row)">编辑</el-button>
                    <el-button size="small" link type="success" @click.stop="generateOne(row)">生成</el-button>
                    <el-button size="small" link type="warning" @click.stop="showHistory(row)">历史</el-button>
                  </template>
                </el-table-column>
              </el-table>
            </el-card>
          </el-col>
          <el-col :span="10">
            <el-card shadow="hover" v-if="selectedTenant">
              <template #header>
                <div class="card-header">
                  <span>📊 {{ selectedTenant.name }}</span>
                  <span class="hint">最近 {{ dailyData.length }} 天</span>
                </div>
              </template>
              <div class="ut-grid">
                <div class="ut-item"><span class="ut-lbl">流量</span><span class="ut-val">{{ tenantUsage?.served_gb?.toFixed(2) || '0' }} GB</span></div>
                <div class="ut-item"><span class="ut-lbl">任务</span><span class="ut-val">{{ tenantUsage?.tasks_succeeded || 0 }} / {{ tenantUsage?.tasks_total || 0 }}</span></div>
                <div class="ut-item"><span class="ut-lbl">成功率</span><span class="ut-val">{{ (tenantUsage?.success_rate || 0).toFixed(1) }}%</span></div>
                <div class="ut-item"><span class="ut-lbl">带宽</span><span class="ut-val">{{ (tenantUsage?.avg_bandwidth_mbps || 0).toFixed(1) }} Mbps</span></div>
              </div>
              <div class="daily-chart" v-if="dailyData.length">
                <div class="dc-title">📈 每日流量（GB）</div>
                <div class="dc-bars">
                  <div v-for="d in dailyData.slice(0, 30).reverse()" :key="d.id" class="dc-bar" :title="d.date + ': ' + d.served_gb.toFixed(2) + 'GB'">
                    <div class="dc-fill" :style="{ height: Math.max(2, (d.served_gb / maxDailyGB * 100)) + '%' }"></div>
                  </div>
                </div>
                <div class="dc-axis">
                  <span>{{ dailyData[dailyData.length-1]?.date }}</span>
                  <span>{{ dailyData[0]?.date }}</span>
                </div>
              </div>
            </el-card>
            <el-card shadow="hover" v-else>
              <el-empty description="👈 点击左侧租户查看用量" />
            </el-card>
          </el-col>
        </el-row>
      </el-tab-pane>

      <el-tab-pane label="📜 账单列表" name="bills">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>📜 月度账单（{{ filteredBills.length }} / {{ allBills.length }}）</span>
              <div class="filter-row">
                <el-select v-model="filterTenant" placeholder="租户" clearable size="small" style="width:140px">
                  <el-option v-for="t in tenants" :key="t.id" :label="t.name" :value="t.id" />
                </el-select>
                <el-select v-model="filterPeriod" placeholder="月份" clearable size="small" style="width:120px">
                  <el-option v-for="p in availablePeriods" :key="p" :label="p" :value="p" />
                </el-select>
                <el-select v-model="filterStatus" placeholder="状态" clearable size="small" style="width:100px">
                  <el-option label="待支付" value="pending" />
                  <el-option label="已支付" value="paid" />
                </el-select>
                <el-button size="small" type="primary" @click="generateAllMonth" :disabled="!filterPeriod">⚡ 生成当月全部</el-button>
              </div>
            </div>
          </template>
          <el-table :data="filteredBills" stripe v-loading="loading" @row-click="openBillDetail">
            <el-table-column label="租户" width="150">
              <template #default="{ row }">
                <strong>{{ row.tenant_name }}</strong>
                <div class="muted-small">{{ row.tenant_id }}</div>
              </template>
            </el-table-column>
            <el-table-column label="账期" width="100">
              <template #default="{ row }"><code class="period-tag">{{ row.period }}</code></template>
            </el-table-column>
            <el-table-column label="明细" width="80">
              <template #default="{ row }">
                <el-tag size="small" effect="plain">{{ row.items?.length || 0 }} 项</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="流量" width="100">
              <template #default="{ row }">{{ row.traffic_gb?.toFixed(2) || '0' }} GB</template>
            </el-table-column>
            <el-table-column label="P95" width="90">
              <template #default="{ row }">{{ row.p95_mbps?.toFixed(1) || '0' }} Mbps</template>
            </el-table-column>
            <el-table-column label="SLA" width="80">
              <template #default="{ row }">
                <span :style="{color: row.sla >= 99.5 ? '#10b981' : row.sla >= 98 ? '#3b82f6' : '#f59e0b'}">{{ row.sla?.toFixed(1) }}%</span>
              </template>
            </el-table-column>
            <el-table-column label="小计" width="100">
              <template #default="{ row }">¥ {{ row.subtotal?.toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="折扣" width="110">
              <template #default="{ row }">
                <span v-if="row.discount > 0" style="color:#10b981">-¥ {{ row.discount.toFixed(2) }} ({{ (row.discount_rate*100).toFixed(0) }}%)</span>
                <span v-else class="muted">无</span>
              </template>
            </el-table-column>
            <el-table-column label="合计" width="120">
              <template #default="{ row }">
                <strong style="color:#ef4444;font-size:14px">¥ {{ row.total?.toFixed(2) }}</strong>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <el-tag size="small" :type="statusType(row.status) as any" effect="dark">{{ statusLabel(row.status) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="120">
              <template #default="{ row }">
                <el-button size="small" link type="primary" @click.stop="openBillDetail(row)">详情</el-button>
                <el-button v-if="row.status === 'pending'" size="small" link type="success" @click.stop="markPaid(row)">收款</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="📈 收入趋势" name="trend">
        <!-- 顶部汇总卡片 -->
        <el-row :gutter="12" class="mb-12">
          <el-col :span="5"><div class="rev-kpi">
            <div class="rev-kpi-icon">💰</div>
            <div class="rev-kpi-body">
              <div class="rev-kpi-val">¥ {{ revKpi.total.toFixed(0) }}</div>
              <div class="rev-kpi-lbl">总营收（{{ revenueMonth }} 月）</div>
            </div>
          </div></el-col>
          <el-col :span="5"><div class="rev-kpi">
            <div class="rev-kpi-icon">📈</div>
            <div class="rev-kpi-body">
              <div class="rev-kpi-val" :style="{color: revKpi.growth >= 0 ? '#10b981' : '#ef4444'}">{{ revKpi.growth >= 0 ? '+' : '' }}{{ revKpi.growth.toFixed(1) }}%</div>
              <div class="rev-kpi-lbl">环比增长</div>
            </div>
          </div></el-col>
          <el-col :span="5"><div class="rev-kpi">
            <div class="rev-kpi-icon">✅</div>
            <div class="rev-kpi-body">
              <div class="rev-kpi-val" style="color:#10b981">{{ revKpi.paidRate.toFixed(1) }}%</div>
              <div class="rev-kpi-lbl">收缴率</div>
            </div>
          </div></el-col>
          <el-col :span="5"><div class="rev-kpi">
            <div class="rev-kpi-icon">⭐</div>
            <div class="rev-kpi-body">
              <div class="rev-kpi-val">¥ {{ revKpi.topAmount.toFixed(0) }}</div>
              <div class="rev-kpi-lbl">TOP 1 租户：{{ revKpi.topName }}</div>
            </div>
          </div></el-col>
          <el-col :span="4"><div class="rev-kpi">
            <div class="rev-kpi-icon">📊</div>
            <div class="rev-kpi-body">
              <div class="rev-kpi-val">¥ {{ revKpi.avgMonthly.toFixed(0) }}</div>
              <div class="rev-kpi-lbl">月均营收</div>
            </div>
          </div></el-col>
        </el-row>

        <!-- 视图切换 -->
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>📈 收入趋势分析（最近 {{ revenueMonth }} 个月）</span>
              <div style="display:flex;gap:8px;align-items:center">
                <el-radio-group v-model="revenueMonth" size="small">
                  <el-radio-button :value="6">6 月</el-radio-button>
                  <el-radio-button :value="12">12 月</el-radio-button>
                </el-radio-group>
                <el-radio-group v-model="revenueView" size="small">
                  <el-radio-button value="stacked">📊 堆叠柱</el-radio-button>
                  <el-radio-button value="line">📈 折线趋势</el-radio-button>
                  <el-radio-button value="pie">🥧 当月占比</el-radio-button>
                  <el-radio-button value="growth">📋 增长率</el-radio-button>
                </el-radio-group>
              </div>
            </div>
          </template>

          <!-- 视图 1：堆叠柱状图 -->
          <div v-if="revenueView === 'stacked'" class="revenue-chart">
            <div v-for="p in revenueByPeriod" :key="p.period" class="rv-col">
              <div class="rv-total-hint">¥ {{ p.total.toFixed(0) }}</div>
              <div class="rv-bar-wrap">
                <div v-for="t in p.tenants" :key="t.tenant_id" class="rv-seg" :style="{height: (t.amount/p.total*100) + '%', background: tenantColor(t.tenant_id)}" :title="t.tenant_name + ': ¥' + t.amount.toFixed(0)">
                  <span v-if="t.amount / p.total > 0.15" class="rv-seg-lbl">¥{{ t.amount.toFixed(0) }}</span>
                </div>
              </div>
              <div class="rv-paid-rate" :style="{color: p.paid_rate >= 95 ? '#10b981' : (p.paid_rate >= 60 ? '#f59e0b' : '#ef4444')}">{{ p.paid_rate.toFixed(0) }}%</div>
              <div class="rv-lbl">{{ p.period }}</div>
            </div>
          </div>

          <!-- 视图 2：折线图 -->
          <div v-else-if="revenueView === 'line'" class="line-chart">
            <svg :viewBox="'0 0 ' + lineChartW + ' ' + lineChartH" preserveAspectRatio="none" class="line-svg">
              <!-- 网格 -->
              <line v-for="g in 5" :key="'g-' + g" :x1="60" :x2="lineChartW - 20" :y1="40 + (g-1)*((lineChartH-100)/4)" :y2="40 + (g-1)*((lineChartH-100)/4)" stroke="#f1f5f9" stroke-dasharray="2 4" />
              <text v-for="g in 5" :key="'gl-' + g" :x="55" :y="44 + (g-1)*((lineChartH-100)/4)" font-size="10" fill="#94a3b8" text-anchor="end">¥{{ Math.round(lineMax * (5-g) / 4) }}</text>
              <!-- 总收入线 -->
              <polyline :points="linePointsTotal" fill="none" stroke="#3b82f6" stroke-width="2.5" />
              <!-- 已收线 -->
              <polyline :points="linePointsPaid" fill="none" stroke="#10b981" stroke-width="2.5" stroke-dasharray="6 3" />
              <!-- 待收线 -->
              <polyline :points="linePointsPending" fill="none" stroke="#f59e0b" stroke-width="2.5" stroke-dasharray="2 2" />
              <!-- 节点圆点 -->
              <circle v-for="(p, i) in revenueByPeriod" :key="'c-' + i" :cx="lineX(i)" :cy="lineYTotal(p)" r="4" fill="#3b82f6" />
              <circle v-for="(p, i) in revenueByPeriod" :key="'cp-' + i" :cx="lineX(i)" :cy="lineYPaid(p)" r="3" fill="#10b981" />
              <!-- X 轴标签 -->
              <text v-for="(p, i) in revenueByPeriod" :key="'xl-' + i" :x="lineX(i)" :y="lineChartH - 20" font-size="10" fill="#64748b" text-anchor="middle">{{ p.period.slice(5) }}</text>
            </svg>
            <div class="line-legend">
              <span><span class="dot" style="background:#3b82f6"></span>总营收</span>
              <span><span class="dot" style="background:#10b981"></span>已收</span>
              <span><span class="dot" style="background:#f59e0b"></span>待收</span>
            </div>
          </div>

          <!-- 视图 3：饼图（当月各租户占比） -->
          <div v-else-if="revenueView === 'pie'" class="pie-chart">
            <svg :viewBox="'0 0 280 240'" class="pie-svg">
              <g transform="translate(120, 120)">
                <path v-for="(s, i) in pieSegments" :key="i" :d="s.path" :fill="s.color" stroke="#fff" stroke-width="2">
                  <title>{{ s.name }}: ¥{{ s.amount.toFixed(0) }} ({{ s.pct.toFixed(1) }}%)</title>
                </path>
                <circle r="40" fill="#fff" />
                <text y="-5" text-anchor="middle" font-size="13" fill="#64748b">当月总营收</text>
                <text y="18" text-anchor="middle" font-size="20" font-weight="700" fill="#0f172a">¥ {{ pieTotal.toFixed(0) }}</text>
              </g>
            </svg>
            <div class="pie-legend">
              <div v-for="s in pieSegments" :key="s.id" class="pl-item">
                <span class="pl-dot" :style="{background: s.color}"></span>
                <span class="pl-name">{{ s.name }}</span>
                <span class="pl-amt">¥ {{ s.amount.toFixed(0) }}</span>
                <span class="pl-pct">{{ s.pct.toFixed(1) }}%</span>
              </div>
            </div>
          </div>

          <!-- 视图 4：增长率 -->
          <div v-else-if="revenueView === 'growth'" class="growth-table">
            <el-table :data="growthRows" stripe size="small">
              <el-table-column prop="period" label="月份" width="120" />
              <el-table-column label="总营收">
                <template #default="{ row }">
                  <span style="font-family:ui-monospace,monospace;font-weight:600">¥ {{ row.total.toFixed(0) }}</span>
                </template>
              </el-table-column>
              <el-table-column label="环比增长">
                <template #default="{ row }">
                  <span v-if="row.growth === null" style="color:#94a3b8">—</span>
                  <span v-else :style="{color: row.growth >= 0 ? '#10b981' : '#ef4444', fontWeight: 700}">
                    {{ row.growth >= 0 ? '↑' : '↓' }} {{ Math.abs(row.growth).toFixed(1) }}%
                  </span>
                </template>
              </el-table-column>
              <el-table-column label="趋势">
                <template #default="{ row }">
                  <div class="growth-bar">
                    <div class="gb-fill" :style="{width: Math.min(Math.abs(row.growth||0)*5, 100) + '%', background: row.growth >= 0 ? '#10b981' : '#ef4444'}" v-if="row.growth !== null"></div>
                    <span v-else style="color:#94a3b8;font-size:11px">首期</span>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="已收/总">
                <template #default="{ row }">
                  <span style="font-family:ui-monospace,monospace">¥ {{ row.paid.toFixed(0) }} / ¥ {{ row.total.toFixed(0) }}</span>
                </template>
              </el-table-column>
              <el-table-column label="收缴率">
                <template #default="{ row }">
                  <el-progress :percentage="row.total > 0 ? (row.paid/row.total*100) : 0" :stroke-width="8" :format="(p: number) => p.toFixed(0) + '%'" />
                </template>
              </el-table-column>
            </el-table>
          </div>

          <el-empty v-if="!revenueByPeriod.length" description="暂无账单数据" />
        </el-card>

        <!-- 颜色图例 -->
        <el-card shadow="hover" class="mt-12" v-if="revenueByPeriod.length">
          <div class="rev-legend">
            <span class="rl-title">租户图例：</span>
            <span v-for="t in tenantLegend" :key="t.id" class="rl-item">
              <span class="rl-dot" :style="{background: tenantColor(t.id)}"></span>{{ t.name }}<span class="rl-amt">¥ {{ t.total.toFixed(0) }}</span>
            </span>
          </div>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="tenantFormVisible" :title="editingTenant._existing ? '编辑租户' : '新增租户'" width="520px">
      <el-form :model="editingTenant" label-width="100px">
        <el-form-item label="租户 ID" required>
          <el-input v-model="editingTenant.id" :disabled="editingTenant._existing" placeholder="如 tenant-5" />
        </el-form-item>
        <el-form-item label="租户名" required>
          <el-input v-model="editingTenant.name" />
        </el-form-item>
        <el-form-item label="地域">
          <el-select v-model="editingTenant.region" style="width:100%">
            <el-option v-for="r in REGIONS" :key="r" :label="regionLabel(r)" :value="r" />
          </el-select>
        </el-form-item>
        <el-form-item label="套餐">
          <el-select v-model="editingTenant.plan" style="width:100%">
            <el-option label="basic（基础）" value="basic" />
            <el-option label="pro（专业）" value="pro" />
            <el-option label="enterprise（企业）" value="enterprise" />
          </el-select>
        </el-form-item>
        <el-form-item label="包月费 ¥">
          <el-input-number v-model="editingTenant.monthly_fee" :min="0" :step="100" style="width:100%" />
        </el-form-item>
        <el-form-item label="单价 ¥/GB">
          <el-input-number v-model="editingTenant.per_gb_price" :min="0" :step="0.1" :precision="3" style="width:100%" />
        </el-form-item>
        <el-form-item label="单价 ¥/Mbps·天">
          <el-input-number v-model="editingTenant.per_mbps_day" :min="0" :step="0.01" :precision="3" style="width:100%" />
        </el-form-item>
        <el-form-item label="联系人"><el-input v-model="editingTenant.contact" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="editingTenant.notes" type="textarea" :rows="2" /></el-form-item>
        <el-form-item label="启用"><el-switch v-model="editingTenant.active" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="tenantFormVisible = false">取消</el-button>
        <el-button type="primary" @click="saveTenant">保存</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="billDetailVisible" size="600px" :title="(selectedBill?.tenant_name || '') + ' · ' + (selectedBill?.period || '')">
      <div v-if="selectedBill" class="bd">
        <div class="bd-status">
          <el-tag size="large" :type="statusType(selectedBill.status) as any" effect="dark">{{ statusLabel(selectedBill.status) }}</el-tag>
          <span v-if="selectedBill.paid_at" class="muted">已于 {{ new Date(selectedBill.paid_at).toLocaleString('zh-CN') }} 支付</span>
        </div>
        <div class="bd-stat-grid">
          <div class="bd-stat"><span class="bds-l">包月费</span><span class="bds-v">¥ {{ selectedBill.monthly_fee?.toFixed(2) }}</span></div>
          <div class="bd-stat"><span class="bds-l">流量</span><span class="bds-v">{{ selectedBill.traffic_gb?.toFixed(2) }} GB</span></div>
          <div class="bd-stat"><span class="bds-l">流量费</span><span class="bds-v">¥ {{ selectedBill.traffic_fee?.toFixed(2) }}</span></div>
          <div class="bd-stat"><span class="bds-l">P95</span><span class="bds-v">{{ selectedBill.p95_mbps?.toFixed(1) }} Mbps</span></div>
          <div class="bd-stat"><span class="bds-l">带宽费</span><span class="bds-v">¥ {{ selectedBill.bandwidth_fee?.toFixed(2) }}</span></div>
          <div class="bd-stat"><span class="bds-l">SLA</span><span class="bds-v">{{ selectedBill.sla?.toFixed(1) }}%</span></div>
          <div class="bd-stat"><span class="bds-l">任务</span><span class="bds-v">{{ selectedBill.tasks_succeeded }} / {{ selectedBill.tasks_total }}</span></div>
          <div class="bd-stat"><span class="bds-l">天</span><span class="bds-v">{{ selectedBill.days_in_month }} 天</span></div>
        </div>
        <div class="bd-section">
          <div class="bd-title">📋 账单明细（{{ selectedBill.items?.length || 0 }} 项）</div>
          <el-table :data="selectedBill.items" stripe size="small">
            <el-table-column prop="description" label="说明" />
            <el-table-column prop="quantity" label="数量" width="90" align="right">
              <template #default="{ row }"><code>{{ row.quantity.toFixed(2) }}</code></template>
            </el-table-column>
            <el-table-column prop="unit_price" label="单价" width="100" align="right">
              <template #default="{ row }">¥ {{ row.unit_price.toFixed(2) }}</template>
            </el-table-column>
            <el-table-column prop="amount" label="金额" width="110" align="right">
              <template #default="{ row }">
                <strong :style="{color: row.amount < 0 ? '#10b981' : '#0f172a'}">¥ {{ row.amount.toFixed(2) }}</strong>
              </template>
            </el-table-column>
          </el-table>
        </div>
        <div class="bd-section">
          <div class="bd-title">💰 费用合计</div>
          <div class="bd-total">
            <div class="bd-total-line"><span>小计</span><span>¥ {{ selectedBill.subtotal?.toFixed(2) }}</span></div>
            <div class="bd-total-line" v-if="selectedBill.discount > 0" style="color:#10b981">
              <span>SLA 折扣（{{ (selectedBill.discount_rate*100).toFixed(0) }}%）</span>
              <span>-¥ {{ selectedBill.discount?.toFixed(2) }}</span>
            </div>
            <div class="bd-total-line final"><span>应付</span><span>¥ {{ selectedBill.total?.toFixed(2) }}</span></div>
          </div>
        </div>
      </div>
    </el-drawer>

    <el-drawer v-model="historyVisible" size="780px" direction="rtl" :title="(historyTenant?.name || '') + ' · 6 个月历史'">
      <div v-if="historyTenant" class="hist">
        <div class="hist-list">
          <div v-for="b in historyList" :key="b.period" class="hist-row" :class="{'paid': b.status === 'paid'}">
            <div class="hist-period"><code>{{ b.period }}</code></div>
            <div class="hist-status">
              <el-tag size="small" :type="statusType(b.status) as any" effect="plain">{{ statusLabel(b.status) }}</el-tag>
            </div>
            <div class="hist-detail">
              <div>流量 {{ b.traffic_gb?.toFixed(2) }} GB · P95 {{ b.p95_mbps?.toFixed(1) }} Mbps</div>
              <div class="muted-small">SLA {{ b.sla?.toFixed(1) }}% · {{ b.tasks_succeeded }}/{{ b.tasks_total }} 任务</div>
            </div>
            <div class="hist-fee">
              <div v-if="b.discount > 0" class="muted-small" style="color:#10b981">-¥ {{ b.discount.toFixed(2) }}</div>
              <strong>¥ {{ b.total?.toFixed(2) }}</strong>
            </div>
            <div class="hist-actions">
              <el-button size="small" link type="primary" @click="openBillDetail(b)">详情</el-button>
              <el-button v-if="b.status === 'pending'" size="small" link type="success" @click="markPaid(b)">收款</el-button>
            </div>
          </div>
          <el-empty v-if="!historyList.length" description="暂无历史账单" />
        </div>
      </div>
    </el-drawer>

    <el-dialog v-model="showSeed" title="注入测试数据" width="420px">
      <p>将创建/重置 4 个租户 + 6 个月历史账单 + N 天用量数据。</p>
      <el-form label-width="100px">
        <el-form-item label="每日用量天数">
          <el-input-number v-model="seedDays" :min="7" :max="90" :step="1" style="width:100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showSeed = false">取消</el-button>
        <el-button type="warning" @click="doSeed" :loading="seedLoading">开始注入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { BillingApi } from '@/api/billing'
import type { Tenant, UsageStats, Bill, DailyUsage } from '@/api/billing'
import { REGION_NAMES, REGION_COLORS } from '@/utils/earth'

const REGIONS = ['cn-east', 'cn-south', 'cn-north', 'global']
const TENANT_COLORS = ['#10b981','#3b82f6','#8b5cf6','#f59e0b','#ef4444','#06b6d4']

const tenants = ref<Tenant[]>([])
const usage = ref<UsageStats[]>([])
const allBills = ref<Bill[]>([])
const dailyData = ref<DailyUsage[]>([])
const historyList = ref<Bill[]>([])

const loading = ref(false)
const activeTab = ref('tenants')

const selectedTenantId = ref<string>('')
const selectedTenant = computed(() => tenants.value.find(t => t.id === selectedTenantId.value))
const tenantUsage = computed(() => usage.value.find(u => u.tenant_id === selectedTenantId.value))

const maxDailyGB = computed(() => Math.max(1, ...dailyData.value.map(d => d.served_gb)))

const filterTenant = ref<string>('')
const filterPeriod = ref<string>('')
const filterStatus = ref<string>('')
const availablePeriods = computed(() => Array.from(new Set(allBills.value.map(b => b.period))).sort().reverse())
const filteredBills = computed(() => {
  return allBills.value.filter(b => {
    if (filterTenant.value && b.tenant_id !== filterTenant.value) return false
    if (filterPeriod.value && b.period !== filterPeriod.value) return false
    if (filterStatus.value && b.status !== filterStatus.value) return false
    return true
  })
})

const pendingCount = computed(() => allBills.value.filter(b => b.status === 'pending').length)
const totalRevenue = computed(() => allBills.value.reduce((s, b) => s + (b.total || 0), 0))
const paidRevenue = computed(() => allBills.value.filter(b => b.status === 'paid').reduce((s, b) => s + (b.total || 0), 0))
const totalGB = computed(() => usage.value.reduce((s, u) => s + (u.served_gb || 0), 0))
const totalTasks = computed(() => usage.value.reduce((s, u) => s + (u.tasks_total || 0), 0))
const avgSLA = computed(() => {
  const arr = usage.value.filter(u => u.tasks_total > 0)
  if (!arr.length) return 0
  return arr.reduce((s, u) => s + u.success_rate, 0) / arr.length
})

const revenueView = ref<'stacked' | 'line' | 'pie' | 'growth'>('stacked')
const revenueMonth = ref(6)
const revenueByPeriod = computed(() => {
  const map: Record<string, any> = {}
  for (const b of allBills.value) {
    if (!map[b.period]) map[b.period] = { period: b.period, total: 0, paid: 0, pending: 0, paid_rate: 0, tenants: [] }
    map[b.period].total += b.total
    if (b.status === 'paid') map[b.period].paid += b.total
    else map[b.period].pending += b.total
    map[b.period].tenants.push({ tenant_id: b.tenant_id, tenant_name: b.tenant_name, amount: b.total })
  }
  for (const k of Object.keys(map)) {
    map[k].paid_rate = map[k].total > 0 ? map[k].paid / map[k].total * 100 : 0
  }
  return Object.values(map).sort((a: any, b: any) => a.period.localeCompare(b.period)).slice(-revenueMonth.value)
})

// 顶部 KPI
const revKpi = computed(() => {
  const list = revenueByPeriod.value
  const total = list.reduce((s, p) => s + p.total, 0)
  const paid = list.reduce((s, p) => s + p.paid, 0)
  // 环比：最后一期 vs 上一期
  let growth = 0
  if (list.length >= 2) {
    const last = list[list.length-1].total
    const prev = list[list.length-2].total
    if (prev > 0) growth = (last - prev) / prev * 100
  }
  // 收缴率
  const paidRate = total > 0 ? paid / total * 100 : 0
  // TOP 1 租户
  const tenantTotals: Record<string, { name: string; total: number }> = {}
  for (const p of list) {
    for (const t of p.tenants) {
      if (!tenantTotals[t.tenant_id]) tenantTotals[t.tenant_id] = { name: t.tenant_name, total: 0 }
      tenantTotals[t.tenant_id].total += t.amount
    }
  }
  const top = Object.values(tenantTotals).sort((a, b) => b.total - a.total)[0] || { name: '—', total: 0 }
  const avgMonthly = list.length ? total / list.length : 0
  return { total, paid, growth, paidRate, topName: top.name, topAmount: top.total, avgMonthly, tenantTotals }
})

// 租户图例（按总营收排序）
const tenantLegend = computed(() => {
  const m = revKpi.value.tenantTotals
  return Object.entries(m).map(([id, v]) => ({ id, name: v.name, total: v.total })).sort((a, b) => b.total - a.total)
})

// 折线图几何
const lineChartW = 720
const lineChartH = 320
const lineMax = computed(() => Math.max(...revenueByPeriod.value.map(p => p.total), 1))
function lineX(i: number) {
  const n = revenueByPeriod.value.length
  if (n <= 1) return 60
  const usableW = lineChartW - 80
  return 60 + (i / (n - 1)) * usableW
}
function lineYTotal(p: any) {
  const usableH = lineChartH - 100
  return 40 + (1 - p.total / lineMax.value) * usableH
}
function lineYPaid(p: any) {
  const usableH = lineChartH - 100
  return 40 + (1 - p.paid / lineMax.value) * usableH
}
const linePointsTotal = computed(() => revenueByPeriod.value.map((p, i) => lineX(i) + ',' + lineYTotal(p)).join(' '))
const linePointsPaid = computed(() => revenueByPeriod.value.map((p, i) => lineX(i) + ',' + lineYPaid(p)).join(' '))
const linePointsPending = computed(() => revenueByPeriod.value.map((p, i) => lineX(i) + ',' + (lineYTotal({total: p.pending} as any))).join(' '))

// 饼图段（当月）
const pieSegments = computed(() => {
  const cur = revenueByPeriod.value[revenueByPeriod.value.length - 1]
  if (!cur) return []
  const segs: any[] = []
  let start = -Math.PI / 2
  for (const t of cur.tenants) {
    const frac = t.amount / cur.total
    const end = start + frac * 2 * Math.PI
    const r = 90
    const x1 = Math.cos(start) * r, y1 = Math.sin(start) * r
    const x2 = Math.cos(end) * r, y2 = Math.sin(end) * r
    const large = frac > 0.5 ? 1 : 0
    const path = `M 0 0 L ${x1.toFixed(2)} ${y1.toFixed(2)} A ${r} ${r} 0 ${large} 1 ${x2.toFixed(2)} ${y2.toFixed(2)} Z`
    segs.push({ id: t.tenant_id, name: t.tenant_name, amount: t.amount, pct: frac * 100, color: tenantColor(t.tenant_id), path })
    start = end
  }
  return segs
})
const pieTotal = computed(() => {
  const cur = revenueByPeriod.value[revenueByPeriod.value.length - 1]
  return cur ? cur.total : 0
})

// 增长率表
const growthRows = computed(() => {
  const list = revenueByPeriod.value
  return list.map((p, i) => {
    let growth: number | null = null
    if (i > 0 && list[i-1].total > 0) growth = (p.total - list[i-1].total) / list[i-1].total * 100
    return { period: p.period, total: p.total, paid: p.paid, growth }
  })
})

const tenantFormVisible = ref(false)
const editingTenant = ref<any>(emptyTenant())
function emptyTenant() { return { id: '', name: '', region: 'cn-east', plan: 'pro', monthly_fee: 999, per_gb_price: 0.5, per_mbps_day: 0.05, contact: '', notes: '', active: true } }

const billDetailVisible = ref(false)
const selectedBill = ref<Bill | null>(null)

const historyVisible = ref(false)
const historyTenant = ref<Tenant | null>(null)

const showSeed = ref(false)
const seedDays = ref(30)
const seedLoading = ref(false)

let timer: number | undefined

function regionLabel(r: string) { return REGION_NAMES[r] || r }
function regionColor(r: string) { return '#' + (REGION_COLORS[r] ?? REGION_COLORS.unknown).toString(16).padStart(6, '0') }
function regionTagType(r: string): 'success' | 'warning' | 'primary' | 'info' {
  if (r === 'cn-east') return 'success'
  if (r === 'cn-south') return 'warning'
  if (r === 'global') return 'primary'
  return 'info'
}
function planTagType(p: string): 'success' | 'warning' | 'danger' | 'info' {
  if (p === 'enterprise') return 'danger'
  if (p === 'pro') return 'warning'
  return 'info'
}
function statusType(s: string): 'info' | 'success' | 'danger' | 'warning' {
  if (s === 'paid') return 'success'
  if (s === 'overdue') return 'danger'
  if (s === 'pending') return 'warning'
  return 'info'
}
function statusLabel(s: string) {
  return { pending: '待支付', paid: '已支付', overdue: '逾期' }[s] || s
}
function tenantColor(id: string) {
  const idx = tenants.value.findIndex(t => t.id === id)
  return TENANT_COLORS[idx % TENANT_COLORS.length]
}

async function refreshAll() {
  loading.value = true
  try {
    const [t, u, b] = await Promise.all([BillingApi.tenants(), BillingApi.usage(), BillingApi.bills()])
    tenants.value = t
    usage.value = u
    allBills.value = b.list
  } catch (e: any) { ElMessage.error(e.message) }
  finally { loading.value = false }
}

async function selectTenant(row: Tenant) {
  selectedTenantId.value = row.id
  try { dailyData.value = await BillingApi.daily(row.id, 30) }
  catch (e: any) { ElMessage.error(e.message) }
}

function openTenantForm(row?: Tenant) {
  if (row) editingTenant.value = { ...row, _existing: true }
  else editingTenant.value = emptyTenant()
  tenantFormVisible.value = true
}

async function saveTenant() {
  const t = editingTenant.value
  if (!t.id || !t.name) { ElMessage.warning('请填写租户 ID 和名称'); return }
  try {
    await BillingApi.upsertTenant(t)
    ElMessage.success('保存成功')
    tenantFormVisible.value = false
    await refreshAll()
  } catch (e: any) { ElMessage.error(e.message) }
}

async function generateOne(row: Tenant) {
  const now = new Date()
  const period = now.getFullYear() + '-' + String(now.getMonth() + 1).padStart(2, '0')
  try {
    await BillingApi.generate(row.id, period)
    ElMessage.success('已生成 ' + row.name + ' ' + period + ' 账单')
    await refreshAll()
  } catch (e: any) { ElMessage.error(e.message) }
}

async function generateAllMonth() {
  if (!filterPeriod.value) return
  try {
    const r = await BillingApi.generateAll(filterPeriod.value)
    ElMessage.success('已生成 ' + r.count + ' 份账单')
    await refreshAll()
  } catch (e: any) { ElMessage.error(e.message) }
}

async function markPaid(row: Bill) {
  try {
    await ElMessageBox.confirm('确认标记 ' + row.tenant_name + ' ' + row.period + ' ¥' + row.total.toFixed(2) + ' 已支付？', '收款确认', { type: 'success' })
    await BillingApi.markPaid(row.tenant_id, row.period)
    ElMessage.success('已标记为已支付')
    await refreshAll()
    if (historyTenant.value) await loadHistory(historyTenant.value)
  } catch (e: any) { if (e !== 'cancel') ElMessage.error(e.message) }
}

function openBillDetail(row: Bill) {
  selectedBill.value = row
  billDetailVisible.value = true
}

async function showHistory(row: Tenant) {
  historyTenant.value = row
  historyVisible.value = true
  await loadHistory(row)
}

async function loadHistory(row: Tenant) {
  try { historyList.value = await BillingApi.tenantHistory(row.id, 6) }
  catch (e: any) { ElMessage.error(e.message) }
}

async function doSeed() {
  seedLoading.value = true
  try {
    const r = await BillingApi.seed(seedDays.value)
    ElMessage.success('已注入 ' + r.tenants?.length + ' 租户 / ' + r.bills?.length + ' 账单 / ' + r.days + ' 天用量')
    showSeed.value = false
    await refreshAll()
  } catch (e: any) { ElMessage.error(e.message) }
  finally { seedLoading.value = false }
}

onMounted(() => { refreshAll(); timer = window.setInterval(refreshAll, 8000) })
onBeforeUnmount(() => { if (timer) clearInterval(timer) })
</script>

<style scoped>
.billing-page { padding: 16px; min-height: calc(100vh - 80px); }
.header { display: flex; justify-content: space-between; align-items: flex-end; margin-bottom: 14px; }
.header h2 { margin: 0 0 4px 0; }
.subtitle { margin: 0; color: #64748b; font-size: 12px; }
.header-right { display: flex; gap: 8px; align-items: center; }
.mb-14 { margin-bottom: 14px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.hint { color: #94a3b8; font-size: 11px; font-weight: normal; }
.muted { color: #94a3b8; }
.muted-small { color: #94a3b8; font-size: 10px; margin-top: 2px; }
.metric-card { background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%); color: #f8fafc; border-radius: 8px; padding: 12px 14px; display: flex; gap: 12px; align-items: center; }
.m-ico { font-size: 28px; }
.m-val { font-size: 24px; font-weight: 800; font-family: ui-monospace, monospace; color: #10b981; }
.m-lbl { font-size: 11px; color: #94a3b8; }
.main-tabs { background: transparent; }
.main-tabs :deep(.el-tabs__content) { padding: 14px 0; }
.ut-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; margin-bottom: 14px; }
.ut-item { background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 6px; padding: 10px; display: flex; justify-content: space-between; align-items: center; }
.ut-lbl { font-size: 11px; color: #64748b; }
.ut-val { font-size: 16px; font-weight: 700; color: #0f172a; font-family: ui-monospace, monospace; }
.daily-chart { background: #f8fafc; border-radius: 6px; padding: 12px; }
.dc-title { font-size: 12px; color: #64748b; margin-bottom: 8px; }
.dc-bars { display: flex; align-items: flex-end; gap: 2px; height: 100px; padding: 0 2px; }
.dc-bar { flex: 1; min-width: 0; height: 100%; display: flex; align-items: flex-end; }
.dc-fill { width: 100%; background: linear-gradient(180deg, #10b981 0%, #34d399 100%); border-radius: 2px 2px 0 0; transition: height 0.3s; min-height: 2px; }
.dc-fill:hover { background: linear-gradient(180deg, #3b82f6 0%, #60a5fa 100%); }
.dc-axis { display: flex; justify-content: space-between; font-size: 10px; color: #94a3b8; margin-top: 4px; font-family: ui-monospace, monospace; }
.period-tag { font-family: ui-monospace, monospace; background: #f1f5f9; padding: 2px 6px; border-radius: 4px; font-size: 11px; color: #475569; }
.filter-row { display: flex; gap: 6px; align-items: center; }
.revenue-chart { display: flex; gap: 12px; align-items: flex-end; height: 280px; padding: 12px 0; }
.rv-col { flex: 1; display: flex; flex-direction: column; align-items: center; gap: 4px; }
.rv-bar-wrap { width: 100%; height: 200px; background: #f8fafc; border-radius: 6px; display: flex; flex-direction: column-reverse; overflow: hidden; border: 1px solid #e2e8f0; }
.rv-seg { width: 100%; transition: all 0.3s; min-height: 1px; cursor: pointer; }
.rv-seg:hover { opacity: 0.8; }
.rv-amt { font-family: ui-monospace, monospace; font-weight: 700; color: #0f172a; font-size: 13px; }
.rv-lbl { font-family: ui-monospace, monospace; font-size: 11px; color: #64748b; }
.bd { padding: 0 12px; }
.bd-status { margin-bottom: 16px; display: flex; align-items: center; gap: 8px; }
.bd-stat-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 6px; margin-bottom: 16px; }
.bd-stat { background: #f8fafc; padding: 8px 12px; border-radius: 6px; display: flex; justify-content: space-between; font-size: 12px; }
.bds-l { color: #64748b; }
.bds-v { font-family: ui-monospace, monospace; font-weight: 700; color: #0f172a; }
.bd-section { margin-bottom: 16px; }
.bd-title { font-weight: 700; font-size: 13px; margin-bottom: 8px; color: #0f172a; }
.bd-total { background: #0f172a; color: #f8fafc; border-radius: 8px; padding: 12px 16px; }
.bd-total-line { display: flex; justify-content: space-between; padding: 4px 0; font-size: 13px; }
.bd-total-line.final { font-size: 18px; font-weight: 800; color: #10b981; border-top: 1px solid #334155; margin-top: 6px; padding-top: 10px; }
.hist { padding: 0 12px; }
.hist-list { display: flex; flex-direction: column; gap: 8px; }
.hist-row { display: grid; grid-template-columns: 90px 90px 1fr 100px 90px; gap: 10px; align-items: center; background: #fff; border: 1px solid #e2e8f0; border-radius: 6px; padding: 10px 12px; }
.hist-row.paid { background: #f0fdf4; border-color: #86efac; }
.hist-row:hover { border-color: #3b82f6; }
.hist-period code { font-family: ui-monospace, monospace; font-size: 12px; font-weight: 700; color: #0f172a; }
.hist-fee { text-align: right; font-family: ui-monospace, monospace; }
.hist-fee strong { font-size: 15px; color: #0f172a; }
.hist-detail { font-size: 12px; }


/* === 收入趋势 KPI === */
.mb-12 { margin-bottom: 12px; }
.mt-12 { margin-top: 12px; }
.rev-kpi {
  display: flex; gap: 10px; align-items: center;
  background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%);
  color: #f8fafc; padding: 10px 12px; border-radius: 6px;
  height: 64px;
}
.rev-kpi-icon { font-size: 24px; flex-shrink: 0; }
.rev-kpi-body { flex: 1; min-width: 0; }
.rev-kpi-val { font-size: 18px; font-weight: 800; font-family: ui-monospace, monospace; color: #10b981; }
.rev-kpi-lbl { font-size: 10px; color: #94a3b8; margin-top: 2px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }

/* === 视图 1：堆叠柱状图（保留+增强） === */
.rv-total-hint { font-size: 11px; color: #64748b; font-family: ui-monospace, monospace; margin-bottom: 2px; }
.rv-seg { position: relative; transition: opacity 0.15s; cursor: pointer; display: flex; align-items: center; justify-content: center; }
.rv-seg:hover { opacity: 0.85; }
.rv-seg-lbl { font-size: 9px; color: #fff; font-family: ui-monospace, monospace; font-weight: 700; text-shadow: 0 1px 2px rgba(0,0,0,0.3); }
.rv-paid-rate { font-size: 11px; font-weight: 700; margin-top: 2px; }

/* === 视图 2：折线图 === */
.line-chart { padding: 16px 8px; }
.line-svg { width: 100%; height: 280px; display: block; }
.line-legend { display: flex; gap: 24px; justify-content: center; padding-top: 4px; font-size: 12px; color: #475569; }
.line-legend .dot { display: inline-block; width: 10px; height: 10px; border-radius: 50%; margin-right: 6px; vertical-align: middle; }

/* === 视图 3：饼图 === */
.pie-chart { display: flex; gap: 24px; padding: 16px; }
.pie-svg { width: 280px; height: 240px; flex-shrink: 0; }
.pie-legend { flex: 1; display: flex; flex-direction: column; gap: 6px; }
.pl-item {
  display: grid; grid-template-columns: 16px 1fr auto auto;
  gap: 8px; align-items: center; padding: 6px 10px;
  background: #f8fafc; border-radius: 4px; font-size: 12px;
}
.pl-dot { width: 12px; height: 12px; border-radius: 50%; }
.pl-name { color: #334155; }
.pl-amt { font-family: ui-monospace, monospace; color: #0f172a; font-weight: 600; }
.pl-pct { font-family: ui-monospace, monospace; color: #64748b; min-width: 48px; text-align: right; }

/* === 视图 4：增长率 === */
.growth-bar { width: 100%; height: 8px; background: #f1f5f9; border-radius: 4px; overflow: hidden; }
.gb-fill { height: 100%; border-radius: 4px; transition: width 0.4s ease; }

/* === 租户图例 === */
.rev-legend { display: flex; gap: 14px; flex-wrap: wrap; align-items: center; }
.rl-title { font-weight: 700; color: #475569; font-size: 12px; }
.rl-item { display: inline-flex; gap: 6px; align-items: center; font-size: 12px; padding: 4px 8px; background: #f8fafc; border-radius: 4px; }
.rl-dot { width: 10px; height: 10px; border-radius: 50%; }
.rl-amt { font-family: ui-monospace, monospace; color: #64748b; margin-left: 4px; }

</style>

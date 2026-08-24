<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const title = computed(() => (route.meta?.title as string) || 'PCDN')
</script>

<template>
  <el-container class="layout">
    <el-aside width="220px" class="aside">
      <div class="brand">
        <span class="logo">⬢</span>
        <span class="name">PCDN 控制台</span>
      </div>
      <el-menu
        :default-active="route.path"
        router
        class="menu"
        background-color="#0f172a"
        text-color="#cbd5e1"
        active-text-color="#60a5fa"
      >
        <el-menu-item index="/dashboard">
          <span>📊</span><span>Dashboard</span>
        </el-menu-item>
        <el-menu-item index="/nodes">
          <span>🖥️</span><span>节点管理</span>
        </el-menu-item>
        <el-menu-item index="/tasks">
          <span>📦</span><span>任务调度</span>
        </el-menu-item>
        <el-menu-item index="/demo3d">
          <span>🌐</span><span>3D 边缘演示</span>
        </el-menu-item>
        <el-menu-item index="/scheduling">
          <span>🎯</span><span>调度智能</span>
        </el-menu-item>
        <el-menu-item index="/billing">
          <span>💰</span><span>商业计费</span>
        </el-menu-item>
        <el-menu-item index="/settings">
          <span>⚙️</span><span>系统设置</span>
        </el-menu-item>
      </el-menu>
      <div class="aside-foot muted">v0.2.0 · MVP + 3D Demo</div>
    </el-aside>

    <el-container>
      <el-header class="header">
        <div class="page-title">{{ title }}</div>
        <div class="header-right muted">edge node scheduler</div>
      </el-header>
      <el-main class="main">
        <router-view v-slot="{ Component }">
          <component :is="Component" />
        </router-view>
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped>
.layout { height: 100vh; }
.aside { background: #0f172a; color: #cbd5e1; }
.brand { display: flex; align-items: center; gap: 8px; padding: 16px; font-size: 18px; font-weight: 600; color: #f8fafc; border-bottom: 1px solid #1e293b; }
.logo { font-size: 22px; color: #60a5fa; }
.menu { border-right: none; }
.aside-foot { padding: 12px 16px; border-top: 1px solid #1e293b; }
.header { display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid #e5e7eb; background: #fff; }
.page-title { font-size: 16px; font-weight: 600; }
.main { background: #f8fafc; padding: 20px; }
</style>

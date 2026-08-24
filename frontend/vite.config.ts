import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
import path from 'node:path'

// 5 个测试节点的本地 metrics 服务地址
// 浏览器只能访问同源端口，因此走 vite proxy 转发
const AGENT_PORTS = [9001, 9002, 9003, 9004, 9005]

// 构造 agent proxy（用 reduce 避免 esbuild 不支持 TS 模板字符串类型断言）
const agentProxies = AGENT_PORTS.reduce<Record<string, any>>((acc, p) => {
  const key = '/agent-' + p
  acc[key] = {
    target: 'http://127.0.0.1:' + p,
    changeOrigin: true,
    rewrite: (path: string) => path.replace(new RegExp('^/agent-' + p), '')
  }
  return acc
}, {})

export default defineConfig({
  plugins: [
    vue(),
    AutoImport({ resolvers: [ElementPlusResolver()] }),
    Components({ resolvers: [ElementPlusResolver()] })
  ],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src')
    }
  },
  server: {
    host: '0.0.0.0',
    port: 5173,
    // 抑制 element-plus + Chrome Permissions Policy violation 警告
    // (el-tooltip/popper content.js 在 teleport 容器里监听 unload，浏览器策略拒绝)
    headers: {
      'Permissions-Policy': 'unload=*'
    },
    proxy: {
      '/api': {
        target: process.env.PCDN_API || 'http://127.0.0.1:8888',
        changeOrigin: true
      },
      '/healthz': {
        target: process.env.PCDN_API || 'http://127.0.0.1:8888',
        changeOrigin: true
      },
      ...agentProxies
    }
  },
  build: {
    target: 'es2020',
    sourcemap: true
  }
})

import axios, { type AxiosInstance } from 'axios'
import { ElMessage } from 'element-plus'

// 通过 Vite 代理转发到后端控制面
// Vite proxy: /api/* → http://127.0.0.1:8888/api/*
// 后端路由前缀: /api/v1/*
// 所以这里 baseURL = '/api/v1'，业务 api 只需写 '/nodes' '/tasks' 等
// 如需修改后端地址，请改 vite.config.ts 的 proxy.target
const baseURL = '/api/v1'

// 默认 token（与后端默认一致；正式场景应来自登录）
const ADMIN_TOKEN = 'admin-demo-token'

export const http: AxiosInstance = axios.create({
  baseURL,
  timeout: 8000
})

http.interceptors.request.use((cfg) => {
  cfg.headers['X-PCDN-Token'] = ADMIN_TOKEN
  return cfg
})

http.interceptors.response.use(
  (resp) => {
    const data = resp.data
    if (data && typeof data === 'object' && 'code' in data) {
      if (data.code !== 0) {
        ElMessage.error(data.msg || '请求失败')
        return Promise.reject(data)
      }
      return data.data
    }
    return data
  },
  (err) => {
    ElMessage.error(err?.message || '网络异常')
    return Promise.reject(err)
  }
)

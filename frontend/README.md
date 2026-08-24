# PCDN Frontend (Vue3 + Vite + TypeScript + Element Plus)

PCDN 控制台前端。

## 启动

```bash
pnpm install     # 或 npm install
pnpm dev         # 开发服务器 http://localhost:5173
```

## 后端代理

通过 Vite 代理把 `/api/*` 和 `/healthz` 转发到 `http://127.0.0.1:8888`。
可在 `vite.config.ts` 中通过环境变量 `PCDN_API` 覆盖。

## 项目结构

- `src/api/`     后端 REST API 封装（http、nodes、tasks、stats）
- `src/stores/`  Pinia 状态管理
- `src/views/`   页面（Dashboard / Nodes / Tasks / Settings）
- `src/router/`  Vue Router 配置
- `src/layouts/` 主布局
- `src/types/`   TypeScript 类型定义
- `src/utils/`   工具方法
- `src/styles/`  全局样式

## 构建

```bash
pnpm build      # 输出 dist/
pnpm preview    # 本地预览构建产物
```

#!/usr/bin/env bash
# 一键启动：后端 + 前端 + 5 个 demo agent + 测试数据
# 要求：本地有 Go >= 1.22、Node >= 20、pnpm >= 9

set -e

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

# ---- 自动探测 Go / Node / pnpm，并把找到的目录 export 进 PATH ----
detect_path() {
	if ! command -v "$1" >/dev/null 2>&1; then
		for p in "/usr/local/go/bin" "/opt/homebrew/bin" "/usr/local/bin"; do
			if [ -x "$p/$1" ]; then
				export PATH="$p:$PATH"
				return 0
			fi
		done
		return 1
	fi
}
detect_path go  || true
detect_path node || true
detect_path npm  || true
detect_path pnpm || true

echo "==> PCDN 一键启动"
echo "    ROOT: $ROOT"
echo "    Go:   $(go version 2>&1 || echo 'NOT FOUND')"
echo "    Node: $(node -v 2>&1 || echo 'NOT FOUND')"
echo "    pnpm: $(pnpm -v 2>&1 || echo 'NOT FOUND')"

mkdir -p "$ROOT/logs"

# 0. 先停掉已有的进程（避免端口冲突）
if [ -f "$ROOT/scripts/stop.sh" ]; then
	bash "$ROOT/scripts/stop.sh" 2>/dev/null || true
fi
if [ -f "$ROOT/scripts/stop-agents.sh" ]; then
	bash "$ROOT/scripts/stop-agents.sh" 2>/dev/null || true
fi
sleep 2

# 1. 后端依赖
if [ ! -f "backend/go.sum" ]; then
  echo "==> go mod tidy"
  (cd backend && go mod tidy)
fi

# 2. 前端依赖
if [ ! -d "frontend/node_modules" ]; then
  echo "==> pnpm install"
  (cd frontend && pnpm install)
fi

# 3. 启动后端（后台）
echo "==> start backend on :8888"
(
  cd backend
  nohup go run ./cmd/server > "$ROOT/logs/backend.log" 2>&1 < /dev/null &
  echo $! > "$ROOT/logs/backend.pid"
)

# 4. 启动前端（后台）
echo "==> start frontend on :5173"
(
  cd frontend
  nohup pnpm dev > "$ROOT/logs/frontend.log" 2>&1 < /dev/null &
  echo $! > "$ROOT/logs/frontend.pid"
)

# 等后端就绪
echo "==> waiting for backend ready..."
for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20; do
  if curl -s -m 1 http://127.0.0.1:8888/healthz > /dev/null 2>&1; then
    echo "  backend ready (after ${i}s)"
    break
  fi
  sleep 1
done

# 5. 启动 5 个 demo agent（上海/杭州/北京/广州/新加坡）
echo "==> start 5 demo agents (cn-east x2 / cn-north / cn-south / global)"
bash "$ROOT/scripts/start-agents.sh" > "$ROOT/logs/agents-startup.log" 2>&1 || true

# 等 agents 在线
echo "==> waiting for agents online..."
for i in 1 2 3 4 5 6 7 8 9 10; do
  cnt=$(curl -s -m 1 -H "X-PCDN-Token: admin-demo-token" http://127.0.0.1:8888/api/v1/stats/overview 2>/dev/null | python3 -c 'import json,sys; print(json.load(sys.stdin).get("data",{}).get("online_nodes",0))' 2>/dev/null || echo 0)
  if [ "$cnt" = "5" ]; then
    echo "  5 agents online (after ${i}s)"
    break
  fi
  sleep 1
done

# 6. 注入测试数据（200 条混合状态）
echo "==> seed 200 test tasks (rich mix of pending/dispatching/running/succeeded/failed)"
curl -s -X POST -H "X-PCDN-Token: admin-demo-token" -H "Content-Type: application/json" \
  -d '{"count":200}' http://127.0.0.1:8888/api/v1/admin/seed-tasks > /dev/null 2>&1 || true

sleep 3
echo
cat << 'BANNER'
================================================
  PCDN 边缘计算控制台已就绪 🎉

  后端控制面:  http://127.0.0.1:8888
  前端界面:    http://127.0.0.1:5173
  Agent 节点:  9001 (上海) / 9002 (杭州)
               9003 (北京) / 9004 (广州)
               9005 (新加坡)

  路由:
    /dashboard    概览
    /nodes        节点管理（含健康度+任务流水）
    /tasks        任务管理（含甘特图）
    /demo3d       3D 边缘演示（含调度脉冲动画）
    /scheduling   调度智能（评分雷达+决策时间线）
    /billing      商业计费
    /settings     系统设置

  Token:  agent-demo-token / admin-demo-token
  日志:   $ROOT/logs/*.log
  停止:   ./scripts/stop.sh
================================================
BANNER

#!/usr/bin/env bash
# 一键启动 5 个测试边缘节点（监听 9001-9005）
# 节点布局：
#   node-1  :9001  cn-east    telecom   8GB   上海
#   node-2  :9002  cn-east    unicom    4GB   杭州
#   node-3  :9003  cn-north   telecom   6GB   北京
#   node-4  :9004  cn-south   mobile    4GB   广州
#   node-5  :9005  global     telecom   2GB   新加坡
#
# 要求：控制面 (后端) 已经启动（默认 :8888）。
# 停止：./scripts/stop-agents.sh

set -e

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

# ---- 自动探测 Go ----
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
detect_path go || true

mkdir -p "$ROOT/logs/agents"

# 节点配置
NODES=(
  "node-1|cn-east|telecom|8192|31.23|121.47|9001"
  "node-2|cn-east|unicom|4096|30.27|120.15|9002"
  "node-3|cn-north|telecom|6144|39.90|116.40|9003"
  "node-4|cn-south|mobile|4096|23.13|113.26|9004"
  "node-5|global|telecom|2048|1.35|103.82|9005"
)

echo "==> PCDN 启动 5 个测试节点"
cd backend

for cfg in "${NODES[@]}"; do
  IFS='|' read -r n region isp cap lat lng port <<< "$cfg"
  echo "  [$n] region=$region isp=$isp capacity=${cap}MB loc=($lat,$lng) listen=:$port"
  nohup go run ./cmd/agent \
    -name "$n" -region "$region" -isp "$isp" \
    -capacity "$cap" -lat "$lat" -lng "$lng" -listen ":$port" \
    > "$ROOT/logs/agents/$n.log" 2>&1 < /dev/null &
  echo $! > "$ROOT/logs/agents/$n.pid"
done

cd "$ROOT"
sleep 5
echo
echo "================================================"
echo "  5 个测试节点已启动"
echo "  Node-1: http://127.0.0.1:9001/metrics (上海-电信)"
echo "  Node-2: http://127.0.0.1:9002/metrics (杭州-联通)"
echo "  Node-3: http://127.0.0.1:9003/metrics (北京-电信)"
echo "  Node-4: http://127.0.0.1:9004/metrics (广州-移动)"
echo "  Node-5: http://127.0.0.1:9005/metrics (新加坡-电信)"
echo "  日志:   $ROOT/logs/agents/"
echo "================================================"
echo
echo "停止: ./scripts/stop-agents.sh"

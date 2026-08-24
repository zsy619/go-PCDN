#!/usr/bin/env bash
# 停止所有测试节点
set -e

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

stop_pid() {
	local f="$1"
	if [ -f "$f" ]; then
		local pid
		pid="$(cat "$f" 2>/dev/null || true)"
		if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
			kill "$pid" 2>/dev/null || true
			sleep 0.3
			kill -9 "$pid" 2>/dev/null || true
	fi
		rm -f "$f"
	fi
}

for n in node-1 node-2 node-3 node-4 node-5; do
	stop_pid "$ROOT/logs/agents/$n.pid"
done

pkill -9 -f 'cmd/agent' 2>/dev/null || true
sleep 1
echo "stopped."

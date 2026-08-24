#!/usr/bin/env bash
# 停止由 dev.sh 启动的进程
set -e

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

stop_pid() {
	local f="$1"
	if [ -f "$f" ]; then
		local pid
		pid="$(cat "$f" 2>/dev/null || true)"
		if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
			echo "stopping pid $pid"
			kill "$pid" 2>/dev/null || true
			sleep 0.5
			kill -9 "$pid" 2>/dev/null || true
		fi
		rm -f "$f"
	fi
}

stop_pid "$ROOT/logs/backend.pid"
stop_pid "$ROOT/logs/frontend.pid"
stop_pid "$ROOT/logs/agent.pid"

# 兜底清理
pkill -f 'cmd/server' 2>/dev/null || true
pkill -f 'cmd/agent' 2>/dev/null || true
pkill -f 'vite' 2>/dev/null || true
sleep 1
echo "done."

#!/bin/bash
set -e

# 进入脚本所在目录（项目根目录）
cd "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

BIN="./server"
PORT=18080
HEALTH_URL="http://127.0.0.1:${PORT}/health"

echo "==> [1/5] 编译"
go build -o "$BIN" ./cmd/server

echo "==> [2/5] 静态检查 go vet"
go vet ./...

echo "==> [3/5] 回归测试 go test（并发类加 -race）"
go test -race ./...

echo "==> [4/5] 单次验证：编译 -> 启动 -> 触发 SIGTERM -> 检查是否泄漏"
SERVER_PORT="${PORT}" "$BIN" &
PID=$!

# 等待服务就绪
ready=0
for i in $(seq 1 40); do
  if curl -sf "$HEALTH_URL" >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 0.25
done

if [ "$ready" -ne 1 ]; then
  echo "ERROR: 服务未能就绪"
  kill -9 "$PID" 2>/dev/null || true
  wait "$PID" 2>/dev/null || true
  exit 2
fi

echo "    服务已就绪，PID=$PID"

# 触发缺陷：发送 SIGTERM，观察进程是否能正常退出
kill -TERM "$PID"

exited=0
for i in $(seq 1 50); do
  if ! kill -0 "$PID" 2>/dev/null; then
    exited=1
    break
  fi
  sleep 0.1
done

if [ "$exited" -ne 1 ]; then
  echo "    进程在 SIGTERM 后 5 秒仍未退出，告警引擎 goroutine 泄漏"
  echo "RESULT: RED (缺陷存在，关闭后进程残留 goroutine、资源未释放)"
  kill -9 "$PID" 2>/dev/null || true
  wait "$PID" 2>/dev/null || true
  echo "==> [5/5] 清理"
  rm -f "$BIN"
  echo "VERIFY DONE (RED)"
  exit 1
fi

wait "$PID" 2>/dev/null || true
echo "    进程在 SIGTERM 后正常退出"
echo "RESULT: GREEN (缺陷已修复，关闭后无残留 goroutine)"

echo "==> [5/5] 清理"
rm -f "$BIN"
echo "VERIFY DONE (GREEN)"

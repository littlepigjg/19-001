#!/bin/bash
set -e

# ============================================
# 缺陷验证脚本：告警引擎 WaitGroup 关闭阻塞
# 判定：缺陷存在（未修复）→ RED；缺陷已修复 → GREEN
# ============================================

ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT_DIR"

SERVER_BIN="./server"
PORT=18080
DATA_DIR=".verify_data"
LOG_FILE=".verify_server.log"
SHUTDOWN_WAIT_SEC=5

SERVER_PID=""

cleanup() {
    if [ -n "$SERVER_PID" ] && kill -0 "$SERVER_PID" 2>/dev/null; then
        kill -9 "$SERVER_PID" 2>/dev/null || true
        wait "$SERVER_PID" 2>/dev/null || true
    fi
    rm -f "$SERVER_BIN" "$LOG_FILE"
    rm -rf "$DATA_DIR"
}
trap cleanup EXIT

echo "==> 环境准备"
rm -rf "$DATA_DIR"
mkdir -p "$DATA_DIR"

echo "==> 编译 go build -o server ./cmd/server"
go build -o "$SERVER_BIN" ./cmd/server

echo "==> 静态检查 go vet ./..."
go vet ./...

echo "==> 回归检查 go test -race ./..."
go test -race ./...

echo "==> 启动服务 (port=${PORT})"
SERVER_PORT="$PORT" DATA_DIR="$DATA_DIR" "$SERVER_BIN" -seed >"$LOG_FILE" 2>&1 &
SERVER_PID=$!

echo "==> 等待健康检查通过"
HEALTHY=0
for i in $(seq 1 30); do
    if curl -s "http://127.0.0.1:${PORT}/health" >/dev/null 2>&1; then
        HEALTHY=1
        echo "服务已就绪"
        break
    fi
    sleep 1
done

if [ "$HEALTHY" != "1" ]; then
    echo "RESULT: FAIL (服务未能就绪，健康检查超时)"
    exit 2
fi

echo "==> 发送 SIGTERM 触发优雅关闭"
kill -TERM "$SERVER_PID"

EXITED=0
for i in $(seq 1 "$SHUTDOWN_WAIT_SEC"); do
    if ! kill -0 "$SERVER_PID" 2>/dev/null; then
        EXITED=1
        break
    fi
    sleep 1
done

if [ "$EXITED" == "1" ]; then
    echo "RESULT: GREEN (进程在 ${SHUTDOWN_WAIT_SEC}s 内正常退出，缺陷已修复)"
    exit 0
else
    echo "RESULT: RED (进程在 ${SHUTDOWN_WAIT_SEC}s 内未退出，优雅关闭阻塞，缺陷存在)"
    kill -9 "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
    exit 1
fi

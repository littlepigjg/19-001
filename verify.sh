#!/bin/bash
set -e

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

PORT=18089
BASE="http://127.0.0.1:${PORT}"
RACE_BIN="${ROOT}/server_race"
SERVER_LOG=""
DATA_DIR=""
SERVER_PID=""

cleanup() {
  if [ -n "$SERVER_PID" ] && kill -0 "$SERVER_PID" 2>/dev/null; then
    kill -TERM "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  [ -n "$SERVER_LOG" ] && rm -f "$SERVER_LOG"
  [ -n "$DATA_DIR" ] && rm -rf "$DATA_DIR"
  rm -f "$RACE_BIN"
}
trap cleanup EXIT

echo "==> 环境准备"
go version

echo "==> 1. 编译 go build ./..."
go build ./...

echo "==> 2. 编译服务 go build -o server ./cmd/server"
go build -o server ./cmd/server

echo "==> 3. 静态检查 go vet ./..."
go vet ./...

echo "==> 4. 回归测试 go test -race ./..."
go test -race ./...

echo "==> 5. 单次验证测试（编译带 race 的服务 -> 启动 -> 并发触发 -> 检查 -> 清理）"
DATA_DIR=$(mktemp -d /tmp/coldchain-race-data.XXXXXX)
SERVER_LOG=$(mktemp /tmp/coldchain-race-log.XXXXXX)
go build -race -o "$RACE_BIN" ./cmd/server

DATA_DIR="$DATA_DIR" SERVER_PORT="$PORT" LOG_LEVEL=error LOG_OUTPUT=stderr GORACE=halt_on_error=1 "$RACE_BIN" -seed >"$SERVER_LOG" 2>&1 &
SERVER_PID=$!

ready=0
for _ in $(seq 1 50); do
  if curl -sf "$BASE/health" >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 0.1
done
if [ "$ready" -ne 1 ]; then
  echo "服务启动失败，日志如下："
  cat "$SERVER_LOG" || true
  exit 1
fi

ORDER_BODY='{"order_no":"ORD-VERIFY-1","route_id":"rt_0001","vehicle_id":"vh_0001","sensor_id":"sen_0001","driver_name":"verify","driver_phone":"13800000000","goods_name":"疫苗","goods_type":"vaccine"}'
CREATE_RESP=$(curl -s -X POST "$BASE/api/v1/orders" -H 'Content-Type: application/json' -d "$ORDER_BODY")
ORDER_ID=$(printf '%s' "$CREATE_RESP" | grep -o '"id":"ord_[a-f0-9]*"' | head -n1 | cut -d'"' -f4)

if [ -z "$ORDER_ID" ]; then
  echo "创建运输单失败：$CREATE_RESP"
  exit 1
fi

curl -s -X PATCH "$BASE/api/v1/orders/${ORDER_ID}/status" -H 'Content-Type: application/json' -d '{"status":"in_transit"}' >/dev/null

TEMP_BODY=$(printf '{"order_id":"%s","sensor_id":"sen_0001","temperature":5.5,"humidity":60,"recorded_at":"2026-08-18T10:00:00+08:00"}' "$ORDER_ID")

set +e
pids=()
for _ in $(seq 1 60); do
  curl -s -X POST "$BASE/api/v1/temperature-records" -H 'Content-Type: application/json' -d "$TEMP_BODY" >/dev/null 2>&1 &
  pids+=("$!")
done
for p in "${pids[@]}"; do
  wait "$p" 2>/dev/null || true
done
set -e

if kill -0 "$SERVER_PID" 2>/dev/null; then
  kill -TERM "$SERVER_PID" 2>/dev/null || true
fi
wait "$SERVER_PID" 2>/dev/null || true
SERVER_PID=""

if grep -q "DATA RACE" "$SERVER_LOG"; then
  echo ""
  echo "=================================================="
  echo "验证结果：RED（缺陷仍存在，检测到数据竞争）"
  echo "=================================================="
  grep -n "WARNING: DATA RACE" "$SERVER_LOG" | head -n 3 || true
  exit 1
else
  echo ""
  echo "=================================================="
  echo "验证结果：GREEN（未检测到数据竞争，缺陷已修复）"
  echo "=================================================="
  exit 0
fi

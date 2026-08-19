#!/bin/bash
set -euo pipefail

# 切换到脚本所在目录（项目根目录）。
cd "$(dirname "$0")"

PORT=18080
BASE="http://127.0.0.1:${PORT}"
SERVER_BIN="./server"
DATA_DIR="$(mktemp -d)"
SERVER_LOG="$(mktemp)"
RACE_LOG="$(mktemp)"

SERVER_PID=""

cleanup() {
    if [ -n "$SERVER_PID" ]; then
        kill "$SERVER_PID" 2>/dev/null || true
        wait "$SERVER_PID" 2>/dev/null || true
    fi
    rm -rf "$DATA_DIR"
    rm -f "$SERVER_BIN" "$SERVER_LOG" "$RACE_LOG"
}
trap cleanup EXIT

echo "===== 1) 编译：go build -o server ./cmd/server ====="
go build -o "$SERVER_BIN" ./cmd/server
echo "BUILD OK"

echo ""
echo "===== 2) 静态检查：go vet ./... ====="
go vet ./...
echo "VET OK"

echo ""
echo "===== 3) 回归测试（并发类加 -race）：go test -race ./... ====="
set +e
go test -race ./... > "$RACE_LOG" 2>&1
RACE_EXIT=$?
set -e
tail -n 25 "$RACE_LOG" || true
if [ "$RACE_EXIT" -eq 0 ]; then
    echo "go test -race ./... : PASS"
else
    echo "go test -race ./... : FAIL（检测到并发缺陷 / 数据竞争）"
fi

echo ""
echo "===== 4) 单次验证测试：启动服务 -> 触发并发 -> 检查 -> 清理 ====="
DATA_DIR="$DATA_DIR" SERVER_PORT="$PORT" "$SERVER_BIN" -seed > "$SERVER_LOG" 2>&1 &
SERVER_PID=$!

# 等待服务就绪。
READY=0
for i in $(seq 1 100); do
    if curl -s -o /dev/null --max-time 2 "$BASE/health" 2>/dev/null; then
        READY=1
        break
    fi
    sleep 0.1
done
if [ "$READY" -ne 1 ]; then
    echo "服务启动失败，日志如下："
    tail -n 30 "$SERVER_LOG" || true
    exit 1
fi
echo "服务已就绪：$BASE/health"

# 预创建一批空闲车辆，保证后续订单写入能进入共享 orders map 的写路径。
VEHICLE_IDS=()
set +e
for i in $(seq 1 40); do
    resp="$(curl -s --max-time 3 -X POST "$BASE/api/v1/vehicles" \
        -H 'Content-Type: application/json' \
        -d "{\"plate_number\":\"VH$(printf '%03d' "$i")\",\"type\":\"refrigerated\",\"max_capacity\":10}" 2>/dev/null || true)"
    vid="$(printf '%s' "$resp" | grep -o '"id":"[^"]*"' | head -n 1 | cut -d'"' -f4 || true)"
    if [ -n "$vid" ]; then
        VEHICLE_IDS+=("$vid")
    fi
done
set -e
echo "预创建可用车辆数：${#VEHICLE_IDS[@]}"

# 并发触发：交错发送 GET /api/v1/orders（读）与 POST /api/v1/orders（写）。
# 注意：并发请求放在子 shell 中执行，避免外层的 `wait` 误等待仍在运行的服务进程。
set +e
(
    for i in $(seq 1 100); do
        curl -s -o /dev/null --max-time 5 "$BASE/api/v1/orders?page=1&size=100" 2>/dev/null &
        if [ "$i" -le "${#VEHICLE_IDS[@]}" ]; then
            vid="${VEHICLE_IDS[$((i - 1))]}"
            curl -s -o /dev/null --max-time 5 -X POST "$BASE/api/v1/orders" \
                -H 'Content-Type: application/json' \
                -d "{\"order_no\":\"VERIFY-${i}\",\"route_id\":\"rt_0001\",\"vehicle_id\":\"${vid}\",\"sensor_id\":\"sen_0001\",\"goods_type\":\"vaccine\"}" 2>/dev/null &
        fi
    done
    wait
)
set -e

# 给致命错误留出落日志的时间。
sleep 1

# 检查服务进程是否崩溃，以及日志是否出现并发 map 读写致命错误。
CRASHED=0
if ! kill -0 "$SERVER_PID" 2>/dev/null; then
    CRASHED=1
fi
PANIC=0
if grep -qE "concurrent map (read|iteration) and map write" "$SERVER_LOG" 2>/dev/null; then
    PANIC=1
fi

echo "服务进程存活：$([ "$CRASHED" -eq 0 ] && echo yes || echo no)"
echo "日志出现并发 map 读写致命错误：$([ "$PANIC" -eq 1 ] && echo yes || echo no)"
if [ "$PANIC" -eq 1 ]; then
    echo "--- 致命错误关键日志 ---"
    grep -E "concurrent map (read|iteration) and map write" "$SERVER_LOG" | head -n 3 || true
fi

# 停掉服务（若还存活）。
if [ "$CRASHED" -eq 0 ]; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
fi
SERVER_PID=""

echo ""
echo "===== 5) 判定 ====="
if [ "$RACE_EXIT" -ne 0 ] || [ "$CRASHED" -eq 1 ] || [ "$PANIC" -eq 1 ]; then
    echo "判定结果：RED（红灯，缺陷存在）"
    exit 1
else
    echo "判定结果：GREEN（绿灯，缺陷已修复）"
    exit 0
fi

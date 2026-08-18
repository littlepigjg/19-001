#!/usr/bin/env bash
#
# 冷链物流温控监控系统镜像构建脚本
#
# 用法：
#   ./build_benzhi_docker.sh [镜像名] [标签] [平台]
#
# 默认参数：
#   镜像名 = coldchain
#   标签   = latest
#   平台   = linux/amd64

set -euo pipefail

IMAGE_NAME="${1:-coldchain}"
IMAGE_TAG="${2:-latest}"
PLATFORM="${3:-linux/amd64}"

echo "==> 检查 Docker 是否可用"

if ! command -v docker >/dev/null 2>&1; then
    echo "错误：未检测到 Docker，请先安装 Docker。"
    exit 1
fi

if ! docker info >/dev/null 2>&1; then
    echo "错误：Docker 守护进程未运行，请先启动 Docker。"
    exit 1
fi

FULL_IMAGE="${IMAGE_NAME}:${IMAGE_TAG}"

echo "==> 开始构建镜像：${FULL_IMAGE}（平台：${PLATFORM}）"
docker build --platform "${PLATFORM}" -f benzhi.Dockerfile -t "${FULL_IMAGE}" .

echo ""
echo "==> 构建成功！"
echo ""
echo "运行示例："
echo "  docker run --rm -p 8080:8080 ${FULL_IMAGE}"
echo ""
echo "带演示数据启动："
echo "  docker run --rm -p 8080:8080 ${FULL_IMAGE} -seed"

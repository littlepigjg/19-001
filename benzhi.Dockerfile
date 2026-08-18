# 冷链物流温控监控系统评测专用 Dockerfile
# 基于 golang:1.22 官方镜像，不使用多阶段编译，保留完整 Go 工具链。
FROM golang:1.22

WORKDIR /app

# 先复制 go.mod 并下载依赖（本项目仅依赖标准库，仍保留该步骤以符合评测流程）。
COPY go.mod ./
RUN go mod download

# 复制全部源代码。
COPY . .

# 预编译验证，保证镜像内可正常 go build。
RUN go build ./...

# 暴露服务端口。
EXPOSE 8080

# 启动服务（镜像内保留完整 Go 工具链，可在容器内 go build / go run）。
CMD ["go", "run", "./cmd/server"]

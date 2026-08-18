# 冷链物流温控监控系统（coldchain）

一个基于纯 Go 标准库实现的冷链物流温控监控后端系统，覆盖运输单管理、温度采集记录、越界告警、站点与线路管理等业务场景。数据使用本地 JSON 文件持久化，不依赖任何数据库或第三方存储。

## 技术栈与特性

- 纯 Go 标准库：仅使用 `net/http`、`sync`、`encoding/json` 等，无第三方依赖
- 端口 `8080`，提供完整的 RESTful API
- 优雅关闭（监听 SIGINT / SIGTERM）
- 健康检查端点 `/health`、`/ready`
- 结构化日志（JSON / 文本）
- 参数校验与统一错误处理
- 后台告警扫描引擎
- 前端页面（`web/`，不计入 Go 代码统计）

## 目录结构

```
.
├── cmd/server/main.go          # 入口文件，优雅关闭
├── internal/
│   ├── config/                 # 配置加载（环境变量 + 可选 JSON 文件）
│   ├── handler/                # HTTP 路由与处理器
│   ├── model/                  # 数据模型与领域常量
│   ├── service/                # 业务逻辑层
│   ├── store/                  # 本地 JSON 存储层
│   └── seed/                   # 演示数据
├── pkg/
│   ├── logger/                 # 结构化日志
│   ├── response/               # 统一响应格式
│   └── util/                   # 通用工具函数
├── web/                        # 前端页面（HTML/CSS/JS）
├── data/                       # 运行时生成的 JSON 数据文件
├── go.mod
├── BUG_CATALOG.md              # 缺陷候选清单
├── benzhi.Dockerfile           # 评测 Dockerfile
├── build_benzhi_docker.sh      # 镜像构建脚本
└── BENZHI_README.md
```

## 本地运行

```bash
# 编译验证
go build ./...

# 直接运行
go run ./cmd/server

# 带演示数据启动（仅当数据为空时注入站点/线路/车辆/传感器/阈值规则）
go run ./cmd/server -seed

# 可选：通过环境变量覆盖配置
SERVER_PORT=9090 LOG_LEVEL=debug DATA_DIR=./data go run ./cmd/server
```

启动后访问前端页面：http://localhost:8080/

## 统一响应格式

```json
{ "code": 0, "message": "ok", "data": { } }
```

- `code = 0` 表示成功；非 0 表示业务错误（如 `40000` 参数错误、`40400` 资源不存在、`40900` 冲突）。

## API 文档

### 健康检查

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 存活探针 |
| GET | `/ready` | 就绪探针 |

### 运输单

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/orders` | 分页查询，支持 `status`、`vehicle_id`、`route_id`、`goods_type` 过滤 |
| POST | `/api/v1/orders` | 创建运输单 |
| GET | `/api/v1/orders/{id}` | 查询单条运输单 |
| PUT | `/api/v1/orders/{id}` | 更新运输单 |
| PATCH | `/api/v1/orders/{id}/status` | 状态流转（`pending` / `in_transit` / `arrived` / `cancelled`） |
| DELETE | `/api/v1/orders/{id}` | 删除已结束的运输单 |

创建运输单请求示例：

```json
{
  "order_no": "ORD-1001",
  "route_id": "rt_0001",
  "vehicle_id": "vh_0001",
  "sensor_id": "sen_0001",
  "driver_name": "张三",
  "driver_phone": "13800000000",
  "goods_name": "新冠疫苗",
  "goods_type": "vaccine"
}
```

### 温度采集记录

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/temperature-records` | 上报温度记录（越界自动生成告警） |
| POST | `/api/v1/temperature-records/batch` | 批量上报温度记录 |
| GET | `/api/v1/temperature-records` | 分页查询，支持 `order_id` 过滤 |
| GET | `/api/v1/temperature-records/export` | 导出 CSV，支持 `order_id` 过滤 |
| GET | `/api/v1/temperature-records/{id}` | 查询单条温度记录 |

上报温度请求示例：

```json
{
  "order_id": "ord_xxx",
  "sensor_id": "sen_0001",
  "temperature": 20.5,
  "humidity": 60,
  "recorded_at": "2026-08-18T10:00:00+08:00"
}
```

### 越界告警

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/alarms` | 分页查询，支持 `order_id`、`status`、`severity` 过滤 |
| GET | `/api/v1/alarms/{id}` | 查询单条告警 |
| PATCH | `/api/v1/alarms/{id}/ack` | 确认告警，请求体 `{ "by": "admin" }` |

### 站点 / 线路 / 车辆 / 传感器 / 阈值规则

| 资源 | 路径 |
|------|------|
| 站点 | `GET/POST /api/v1/stations`，`GET/PUT/DELETE /api/v1/stations/{id}` |
| 线路 | `GET/POST /api/v1/routes`，`GET/PUT/DELETE /api/v1/routes/{id}` |
| 车辆 | `GET/POST /api/v1/vehicles`，`GET/PUT/DELETE /api/v1/vehicles/{id}` |
| 传感器 | `GET/POST /api/v1/sensors`，`GET/PUT/DELETE /api/v1/sensors/{id}` |
| 阈值规则 | `GET/POST /api/v1/thresholds`，`GET/PUT/DELETE /api/v1/thresholds/{id}` |

### 统计 / 报告 / 分析

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/stats/orders` | 运输单状态统计 |
| GET | `/api/v1/stats/temperature?order_id=xxx` | 温度统计 |
| GET | `/api/v1/stats/alarms` | 告警统计 |
| GET | `/api/v1/reports/orders/{id}/timeline` | 运输单完整时间线 |
| GET | `/api/v1/reports/routes/{id}/overview` | 线路总体视图 |
| GET | `/api/v1/analysis/temperature?order_id=xxx` | 温度越界分析 |

## Docker 构建与运行

```bash
# 赋予脚本执行权限
chmod +x build_benzhi_docker.sh

# 使用默认参数构建（镜像名 coldchain，标签 latest，平台 linux/amd64）
./build_benzhi_docker.sh

# 或指定参数
./build_benzhi_docker.sh coldchain v1.0.0 linux/amd64

# 运行容器
docker run --rm -p 8080:8080 coldchain:latest

# 带演示数据运行
docker run --rm -p 8080:8080 coldchain:latest -seed
```

## 测试命令示例

```bash
# 编译全部包
go build ./...

# 静态检查
go vet ./...

# 运行（后台），并验证健康检查
go run ./cmd/server -seed &
curl -s http://localhost:8080/health
curl -s http://localhost:8080/api/v1/stats/orders
```

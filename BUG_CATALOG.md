# BUG_CATALOG — 冷链物流温控监控系统缺陷候选清单

> 本清单针对本项目（`coldchain`，大型规模，30 个缺陷）整理。
> 每个缺陷均为**跨文件缺陷**：注入时需要同时修改至少 2 个文件，且注入后项目仍能编译通过并正常运行。
> 缺陷为运行时缺陷，可稳定复现，彼此相互独立。类别覆盖 concurrency / nil / slice / error / context / defer / other。

字段说明：
- `bug_id`：唯一标识，格式 `{项目缩写}-{类别}-{序号}`，项目缩写为 `cold`。
- `植入位置`：多个 `文件路径.函数名`，用顿号分隔（至少 2 个文件）。

| bug_id | bug_category | 缺陷描述 | 植入位置 | 预期表现 | 触发方式 | 缺陷难度 |
|--------|--------------|----------|----------|----------|----------|----------|
| cold-concur-001 | concurrency | 查询运输单列表漏加读锁，与写操作并发竞争 | internal/store/order_store.go.ListOrders、internal/service/order_service.go.ListOrders | 高并发下 panic "concurrent map read and map write" | 并发调用 GET /api/v1/orders 与 POST /api/v1/orders | 3 |
| cold-concur-002 | concurrency | 告警引擎 WaitGroup 计数错配致关闭阻塞或提前退出 | internal/service/alert_engine.go.Start、internal/service/alert_engine.go.Stop | 优雅关闭时进程 hang 或引擎 goroutine 未被等待 | 启动服务后发送 SIGTERM 触发关闭 | 3 |
| cold-concur-003 | concurrency | 停止通道未关闭导致告警引擎 goroutine 泄露 | internal/service/alert_engine.go.Stop、cmd/server/main.go | 关闭后进程残留 goroutine、资源未释放 | 启动服务后发送 SIGTERM，观察 goroutine 数量 | 3 |
| cold-concur-004 | concurrency | 传感器状态更新漏加锁，与温度写并发竞争 | internal/store/temperature_store.go.CreateTemperatureRecord、internal/store/sensor_store.go.UpdateSensorLastSeen | 并发上报时对 sensors map 出现 data race | 并发调用 POST /api/v1/temperature-records | 4 |
| cold-concur-005 | concurrency | 返回内部 map 元素指针致状态更新与查询共享竞争 | internal/store/order_store.go.GetOrder、internal/service/order_service.go.UpdateOrderStatus | 更新状态与查询并发时数据竞争、字段不一致 | 并发 GET 运输单 + PATCH 运输单状态 | 4 |
| cold-concur-006 | concurrency | 实时上报与后台扫描并发写告警未去重 | internal/service/temperature_service.go.RecordTemperature、internal/service/alert_engine.go.scan | 同一条越界记录生成重复告警 | 上报越界温度并等待告警扫描周期 | 4 |
| cold-nil-001 | nil | 阈值规则 map 未初始化导致向 nil map 写入 | internal/store/store.go.init、internal/store/threshold_store.go.CreateThresholdRule | 创建阈值规则时 panic "assignment to entry in nil map" | 调用 POST /api/v1/thresholds 创建规则 | 2 |
| cold-nil-002 | nil | 实际发运/到达时间为空时解引用 nil 指针 | internal/service/report_service.go.OrderTimeline、internal/service/analysis_service.go.AnalyzeTemperature | 查询未发运运输单时 panic nil pointer dereference | GET /api/v1/reports/orders/{id}/timeline（未发运） | 3 |
| cold-nil-003 | nil | 装了 nil 指针的接口与 nil 比较为假 | internal/service/order_service.go.GetOrder、internal/handler/order_handler.go.getOrder | 查询不存在运输单时误判为成功、data 为 null | GET /api/v1/orders/{不存在的id} | 4 |
| cold-nil-004 | nil | 站点查询返回 nil 未校验导致解引用崩溃 | internal/store/station_store.go.GetStation、internal/service/route_service.go.CreateRoute | 创建含不存在站点的线路时 panic nil pointer | POST /api/v1/routes 带非法站点 ID | 3 |
| cold-slice-001 | slice | append 后共享底层数组导致记录互相覆盖 | internal/service/stats_service.go.TemperatureStats、internal/store/temperature_store.go.ListTemperatureRecordsByOrder | 统计结果或后续记录被覆盖、数据错乱 | GET /api/v1/stats/temperature?order_id=xxx | 4 |
| cold-slice-002 | slice | 子切片写回污染原数组数据 | internal/store/query.go.Paginate、internal/service/alarm_service.go.ListAlarms | 修改分页结果污染底层数据或相邻页数据 | 分页查询告警后修改返回元素 | 3 |
| cold-slice-003 | slice | 容量估算错误导致写入越界 | pkg/util/sliceutil.go.Reverse、internal/service/analysis_service.go.AnalyzeTemperature | 分析温度时 panic index out of range | GET /api/v1/analysis/temperature?order_id=xxx | 3 |
| cold-slice-004 | slice | 空站点列表直接索引导致越界 | internal/model/route.go.OriginStationID、internal/service/order_service.go.CreateOrder | 创建空站点线路运输单时 index out of range | POST /api/v1/orders 关联空站点线路 | 2 |
| cold-error-001 | error | 错误包装丢失 %w 导致 errors.Is 失效 | internal/service/temperature_service.go.RecordTemperature、internal/handler/helpers.go.mapError | 不存在运输单上报温度返回 400 而非 404 | POST /api/v1/temperature-records 带不存在 order_id | 3 |
| cold-error-002 | error | err 被 := 遮蔽导致错误被吞 | internal/service/order_service.go.CreateOrder、internal/store/order_store.go.CreateOrder | 单号重复时仍返回成功、错误被吞 | POST /api/v1/orders 使用重复单号 | 4 |
| cold-error-003 | error | 仅比较错误字符串而非 sentinel 错误 | internal/handler/helpers.go.mapError、internal/service/station_service.go.CreateStation | 编码重复错误被误判为 400 而非 409 | POST /api/v1/stations 使用重复 code | 3 |
| cold-error-004 | error | 忽略传感器刷新错误导致状态不一致 | internal/service/temperature_service.go.RecordTemperature、internal/store/sensor_store.go.UpdateSensorLastSeen | 上报后传感器 LastSeen 未更新 | 上报温度但传感器不存在 | 2 |
| cold-context-001 | context | 取消信号未向服务层下游传播 | internal/handler/middleware.go、internal/service/temperature_service.go.RecordTemperature | 客户端取消后服务端仍继续处理 | 请求中途断开连接 | 3 |
| cold-context-002 | context | context 存入结构体后复用导致已取消 | internal/service/alert_engine.go、cmd/server/main.go | 关闭后引擎仍使用已取消的 ctx | 发送 SIGTERM 后观察日志 | 4 |
| cold-context-003 | context | 批量循环忽略 ctx.Err() 取消不生效 | internal/service/temperature_service.go.BulkRecordTemperatures、internal/handler/temperature_handler.go.batchRecordTemperature | 批量上报取消后仍继续处理 | 大批量上报后立即取消请求 | 3 |
| cold-context-004 | context | 分析计算未检查取消导致无效计算 | internal/service/analysis_service.go.AnalyzeTemperature、internal/handler/analysis_handler.go.analyzeTemperature | 取消后仍执行完整分析 | GET /api/v1/analysis/temperature 后取消 | 2 |
| cold-defer-001 | defer | 循环内 defer 直到函数返回才执行 | internal/service/temperature_service.go.BulkRecordTemperatures、internal/store/json_file.go.saveEntities | 批量上报时资源/句柄堆积 | 大批量上报温度记录 | 3 |
| cold-defer-002 | defer | defer 修改命名返回值导致结果错误 | internal/service/alarm_service.go.AcknowledgeAlarm、internal/handler/alarm_handler.go.ackAlarm | 确认告警后返回 nil 或错误对象 | PATCH /api/v1/alarms/{id}/ack | 4 |
| cold-defer-003 | defer | error 分支跳过资源释放 | internal/service/order_service.go.CreateOrder、internal/store/vehicle_store.go.UpdateVehicleStatus | 创建失败后车辆状态未回滚 | 创建运输单触发后续错误 | 3 |
| cold-defer-004 | defer | ticker 停止 defer 位置错误致资源泄露 | internal/service/alert_engine.go.run、cmd/server/main.go | 定时器未释放或多定时器 | 多次启停告警引擎 | 3 |
| cold-other-001 | other | 状态机允许非法流转 | internal/service/order_service.go.UpdateOrderStatus、internal/model/transport_order.go.IsFinished | pending 直接跳 arrived 被接受 | PATCH 状态直接置为 arrived | 3 |
| cold-other-002 | other | 阈值边界比较符错误致误报/漏报 | internal/model/transport_order.go.IsTemperatureOK、internal/service/alarm_evaluator.go.Evaluate | 等于阈值时误报或漏报告警 | 上报等于阈值的温度 | 4 |
| cold-other-003 | other | 时间窗口时区不一致致漏扫 | internal/service/alert_engine.go.scan、pkg/util/timeutil.go.ParseTime | 越界记录在窗口内被漏扫 | 上报带时区记录后等待扫描 | 4 |
| cold-other-004 | other | 分页偏移 off-by-one 致越界/漏数据 | internal/store/query.go.Paginate、internal/service/order_service.go.ListOrders | 末页越界或漏一条 | 分页查询最后一页 | 2 |

> 说明：以上 30 个缺陷均已映射到真实函数，注入时需按「植入位置」跨文件同时修改；单个 `.go` 文件作为植入点的缺陷数均不超过 9（≤30%），满足单文件占比约束。

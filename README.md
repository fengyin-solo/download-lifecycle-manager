# 下载管理器（dloader）

轻量下载任务管理服务：任务、分片与操作历史管理，支持任务状态机流转（待下载→下载中→暂停/完成/失败）、分片拆分、进度聚合、失败重试与状态统计。

纯 Go 标准库实现（`net/http` + 标准库），零第三方依赖，内存存储。

## 运行

```bash
go run ./cmd/server
# 或
go build -o server ./cmd/server && ./server
```

环境变量：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 监听端口 |
| `ADDR` | `:8080` | 完整监听地址（覆盖 PORT） |
| `MAX_PAGE_SIZE` | `100` | 分页最大条数 |
| `CHUNK_SIZE` | `1048576` | 默认分片大小（字节） |
| `LOG_LEVEL` | `info` | 日志级别（debug/info/warn/error） |

## 业务说明

- 任务状态机：`pending → downloading → paused/completed/failed`，`paused/failed → downloading`（恢复/重试）。
- 启动任务时若尚未拆分，会按 `CHUNK_SIZE` 自动把 `total_size` 拆成若干分片。
- 更新分片下载进度会自动聚合写回任务的 `downloaded_size`。
- 失败任务累计 `retry_count`，仅当 `retry_count < max_retries` 时允许重试。
- 所有大小字段单位为字节（`int64`）。

## API 一览

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/tasks` | 创建下载任务 |
| `GET /api/tasks` | 分页查询任务（status/keyword） |
| `GET /api/tasks/{id}` | 查询单个任务 |
| `PUT /api/tasks/{id}` | 更新任务（file_name/max_retries） |
| `DELETE /api/tasks/{id}` | 删除任务 |
| `POST /api/tasks/{id}/start` | 启动任务（自动拆片） |
| `POST /api/tasks/{id}/pause` | 暂停任务 |
| `POST /api/tasks/{id}/complete` | 完成任务 |
| `POST /api/tasks/{id}/fail` | 标记失败（body: reason） |
| `POST /api/tasks/{id}/retry` | 重试失败任务 |
| `GET /api/tasks/{id}/progress` | 查询任务进度 |
| `POST /api/chunks` | 创建分片 |
| `GET /api/chunks` | 分页查询分片（task_id/status） |
| `GET /api/chunks/{id}` | 查询单个分片 |
| `PUT /api/chunks/{id}` | 更新分片进度（downloaded/status） |
| `DELETE /api/chunks/{id}` | 删除分片 |
| `GET /api/histories` | 分页查询历史（task_id/action） |
| `GET /api/histories/{id}` | 查询单条历史 |
| `GET /api/stats/tasks` | 任务状态统计 |
| `GET /api/stats/chunks` | 分片状态统计 |
| `GET /api/stats/overview` | 下载概览统计（任务/字节/完成率） |
| `GET /api/stats/bandwidth` | 各状态任务字节分布 |
| `GET /api/stats/histories` | 操作历史动作分布统计 |
| `GET /api/stats/retries` | 失败任务重试统计 |
| `GET /api/tasks/{id}/chunks-summary` | 任务分片进度汇总 |
| `POST /api/tasks/batch-retry` | 批量重试失败任务 |
| `POST /api/tasks/batch-pause` | 批量暂停下载中任务 |
| `POST /api/tasks/batch-delete-completed` | 批量删除已完成任务 |

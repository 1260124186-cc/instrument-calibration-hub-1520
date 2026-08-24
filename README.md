# 实验仪器校准与运行记录服务

## 能力
服务为实验管理员和维护人员提供仪器登记、运行记录、校准计划和异常提醒能力，数据保存在进程内，重启后清空。

## 目录
- `cmd/server`：HTTP 服务入口。
- `internal/config`：端口与时钟配置。
- `internal/instrument`：仪器模型、校验、存储和业务服务。
- `internal/runrecord`：运行模型、校验、存储和业务服务。
- `internal/calibration`：校准模型、校验、存储和业务服务。
- `internal/alert`：提醒模型、校验、存储和业务服务。
- `internal/httpapi`：路由、请求解析和响应格式。
- `internal/shared`：错误、分页、时钟和 JSON 辅助函数。

## 启动
```bash
go run ./cmd/server
```
默认监听 `:8080`，可通过 `PORT` 修改。

## 验证
```bash
go build ./...
go test ./...
```

## 主要接口
- `GET /healthz`
- `POST /instruments`、`GET /instruments/{id}`、`GET /instruments`
- `POST /runs`、`GET /runs?instrument_id=...`
- `POST /calibrations`、`GET /calibrations`、`POST /calibrations/{id}/complete`
- `GET /alerts`、`POST /alerts/{id}/acknowledge`

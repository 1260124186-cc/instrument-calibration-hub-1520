# instrument-calibration-hub__011 Docker 交付说明

基于 Go 实现的实验仪器校准与运行记录后端服务，一款基于 Go 的后端服务，处理实验仪器登记、运行记录、校准计划与异常提醒。

## 项目概览
- 服务为实验管理员和维护人员提供仪器登记、运行记录、校准计划和异常提醒能力，数据保存在进程内，重启后清空。
- Go module: `example.com/instrumentcalibrationhub`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh instrument-calibration-hub__011-benzhi linux/amd64
docker run --rm -it instrument-calibration-hub__011-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8080`

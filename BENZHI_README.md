# 流式管道扇出

把记录流经过滤/映射/批处理 Stage，再扇出到内存或文件 Sink；支持快照定义、Close 后拒绝 Push，以及管理页试推。


## 环境

- 镜像：`benzhi.Dockerfile` 基于 `golang:1.22`（官方多架构）
- `go.mod` 语言版本：go 1.22
- 容器内使用镜像自带工具链即可

## 标准命令

```bash
go build ./...
go test ./... -count=1
go vet ./...
```

## 构建评测镜像（须双架构）

验证请用 `bash -c`（勿用 `bash -lc`）。

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh go-pipefan linux/amd64
docker run --platform linux/amd64 --rm go-pipefan:latest bash -c 'go build ./...'

./build_benzhi_docker.sh go-pipefan linux/arm64
docker run --platform linux/arm64 --rm go-pipefan:latest bash -c 'go build ./...'
```

构建阶段已 `go mod download`；容器内编译不应再出现 `downloading ...`。

# go-pipefan

流式管道扇出库 + 管理服务：记录经 Stage（filter/map/batch）处理后扇出到多个 Sink。

## Build / Test

```bash
go build ./...
go test ./... -count=1
```

## Daemon

```bash
go run ./cmd/piped -addr :8098 -web web
```

Management page: http://127.0.0.1:8098/

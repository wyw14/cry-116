基于 Go 实现的 BeamSafe 项目，一款粒子加速器束流运行与辐射安全联锁服务，协调运行周期、设备证据和安全终态。

# BeamSafe

BeamSafe 使用文件事件日志保存本地运行事实，通过 HTTP 提供运行、磁铁、真空、许可和联锁操作入口。

## Build

```text
go build -mod=vendor ./...
```

## Run

```text
go run -mod=vendor ./cmd/beamsafe -addr 127.0.0.1:21216 -data data/beamsafe -web web
```

打开 `/run.html`、`/magnets.html`、`/vacuum.html` 或 `/interlocks.html` 进入对应控制页面。

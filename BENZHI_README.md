基于 Go 实现的 FlueGuard 项目，一款垃圾焚烧烟气联控服务，协调燃烧、余热回收、净化设备、运行许可与故障恢复。

## 功能

FlueGuard 提供焚烧运行、炉排与余热锅炉状态协调，联动脱酸给料、活性炭投加、布袋除尘、排放采样和受控旁路。服务使用本地事件日志与原子快照保存运行状态，并提供 Operations、Equipment、Interlocks 和 Incidents 四个运营页面。

## 构建

```text
go build -mod=vendor ./...
```

## 运行

```text
go run -mod=vendor ./cmd/flueguard
```

服务默认监听 `127.0.0.1:21248`。可通过 `FLUEGUARD_ADDR`、`FLUEGUARD_DATA` 和 `FLUEGUARD_WEB` 配置监听地址、数据目录和页面目录。

# ZTimer

定时任务服务。项目根目录就是 Go 模块，服务入口为 `cmd/ztimer`。

```bash
./start.sh
curl -fsS -X POST http://127.0.0.1:19001/ztimer/callback
./stop.sh
```

启动脚本通过 Docker Compose 构建 ztimer，启动 MySQL、Redis 和 etcd。端口、运行参数、数据卷和本机调试方式见 [启动说明](README-启动说明.md)。

| 路径 | 用途 |
| --- | --- |
| `api/ztimer/v1/` | ZTimer 的 Protobuf 定义和 gRPC 客户端、服务端代码 |
| `cmd/ztimer/` | 服务入口、依赖注入和日志接入 |
| `internal/` | 接口、调度、触发、执行和持久化 |
| `configs/config.yaml` | 服务配置和本机运行默认值 |
| `sql/ztimer.sql` | 初始化定时器和任务表 |
| `third_party/watchtower/` | 本地 Go 模块，由 go.mod 的 replace 引用 |
| `压测/` | wrk 压测脚本，会批量创建定时器 |

开发时在根目录运行 `make build` 编译服务，运行 `go test ./...` 检查各包。修改接口或配置 Proto 后，分别使用 `make api` 或 `make config` 重新生成代码。修改依赖注入声明后运行 `make generate` 生成 `cmd/ztimer/wire_gen.go`，该命令使用固定版本的 Wire。

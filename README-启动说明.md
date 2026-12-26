# ZTimer 启动说明

## Docker Compose

在项目根目录执行，需安装 Docker 和 Compose 插件。

```bash
./start.sh                       # 构建并启动
docker compose ps                # 查看状态
docker compose logs -f ztimer    # 查看日志
```

| 组件 | 宿主机地址 | Compose 网络地址 |
| --- | --- | --- |
| ztimer HTTP | 127.0.0.1:19001 | ztimer:9001 |
| ztimer gRPC | 127.0.0.1:9002 | ztimer:9002 |
| MySQL | 仅容器内访问 | mysql:3306 |
| Redis | 仅容器内访问 | redis:6379 |
| etcd | 仅容器内访问 | etcd:2379 |

HTTP 默认映射到 19001，避开本机 MinIO 的 9001。可在根目录的 `.env` 中设置 `ZTIMER_HTTP_PORT` 和 `ZTIMER_GRPC_PORT`。修改后重新运行 `./start.sh`。

首次启动时，MySQL 在空数据卷中自动执行 `sql/ztimer.sql`，创建 `bitstorm-svr-go` 库的 `ztimer` 和 `timer_task` 表。Compose 使用独立数据卷，不会导入宿主机原有数据。该 SQL 包含删表语句，请勿对已有业务库手动执行。

本地开发密码可通过 `ZTIMER_MYSQL_PASSWORD` 和 `ZTIMER_REDIS_PASSWORD` 设置。MySQL 密码应在首次初始化前设置，已有数据卷中的账号密码不会随环境变量改变。容器默认关闭 Watchtower 远程上报，如需启用，设置容器可访问的 `WATCHTOWER_URL` 和 `WATCHTOWER_LEVEL=INFO`。

## 从旧版本升级

服务在 etcd 中注册为 `ztimer-svr`。使用服务发现的客户端需要更新服务名。新的 HTTP 路径前缀为 `/ztimer`，gRPC 服务为 `api.ztimer.v1.ZTimer`。服务端仍接受旧的 HTTP 和 gRPC 调用路径。

仅当旧数据库仍有 `xtimer` 表且没有 `ztimer` 表时，先停止旧应用，备份数据库，然后在 `bitstorm-svr-go` 库中执行一次 `RENAME TABLE xtimer TO ztimer;`。已有 `ztimer` 表的环境可直接启动。

## 验证和停止

```bash
curl -fsS -X POST http://127.0.0.1:19001/ztimer/callback
docker compose exec etcd etcdctl get --prefix /microservices/ztimer-svr/
./stop.sh
```

回调接口应返回 `"code":0`。停止脚本执行 `docker compose down`，保留数据卷。

## 本机调试

在本机已有依赖并已导入表结构时，可从根目录直接启动。默认连接 127.0.0.1 的 MySQL 3306、Redis 6379 和 etcd 20002，可用 `ZTIMER_MYSQL_ADDR`、`ZTIMER_REDIS_ADDR`、`ZTIMER_ETCD_ADDR` 覆盖。默认用户为 `root`。通过 `ZTIMER_MYSQL_USER`、`ZTIMER_MYSQL_PASSWORD` 和 `ZTIMER_REDIS_PASSWORD` 指定本机凭据，或在不提交的 `configs/local.yaml` 中设置 `MYSQL_USER`、`MYSQL_PASSWORD` 和 `REDIS_PASSWORD`。直接运行 Go 程序时不会自动读取 Compose 的 `.env`。

```bash
make build
ZTIMER_HTTP_ADDR=127.0.0.1:19001 ZTIMER_GRPC_ADDR=127.0.0.1:9002 ./bin/ztimer
```

本机调试与 Compose 默认使用相同的宿主机端口，切换前先停止另一种运行方式。

# SupplyPilot

## 本地 MySQL

先启动 Docker Desktop，在项目根目录执行：

```powershell
docker compose up -d --wait mysql
docker compose ps
```

默认使用 MySQL 8.4。首次初始化数据卷时，Compose 自动执行 `backend/migrations/` 下已挂载的 `product.sql`、`warehouse.sql` 和 `inventory.sql`，创建商品、仓库和库存模块的表。

| 配置项 | 本地开发值 |
| --- | --- |
| 地址 | `127.0.0.1:3306` |
| 数据库 | `supply_pilot` |
| 用户名 | `supplypilot` |
| 密码 | `supplypilot_dev` |
| root 密码 | `supplypilot_root_dev` |
| 字符集 | `utf8mb4` |
| 时区 | `Asia/Shanghai`（UTC+8） |

上述密码仅用于本地开发。连接配置位于 `backend/configs/config.yaml`；更改 Compose 中的用户名、密码、数据库或端口时，请同步修改 DSN。若本机 3306 已被占用，可将端口映射改成 `127.0.0.1:3307:3306`，并将 DSN 端口改为 3307。

查看表结构（按提示输入开发用户密码）：

```powershell
docker compose exec mysql mysql -usupplypilot -p supply_pilot -e "SHOW CREATE TABLE products;"
```

## 生成 Go 数据访问代码

数据库初始化完成后，从 `backend` 目录执行：

```powershell
cd backend
go mod download
go run -mod=mod ./cmd/gen
```

生成器读取 `configs/config.yaml`，根据商品、仓库和库存模块的六张表生成模型到 `internal/data/model`，查询代码到 `internal/data/query`。也可通过 `-conf`、`-dsn`、`-out` 指定配置文件、连接字符串、查询代码输出目录：

```powershell
go run -mod=mod ./cmd/gen -conf ./configs/config.yaml -out ./internal/data/query
```

## 停止与持久化

在项目根目录执行 `docker compose stop mysql` 停止数据库；再次执行启动命令即可恢复。数据保存在 Docker 命名卷 `mysql_data` 中。

MySQL 官方镜像只会在数据目录为空时运行初始化 SQL；后续新增或修改初始化 SQL 时，已有数据库需要手动执行相应迁移。已有数据卷需要在启动 Compose 后，在 MySQL 客户端选中 `supply_pilot`，并手动执行新增的脚本。缺少仓库表时执行 `source /docker-entrypoint-initdb.d/002-warehouses.sql`，缺少库存模块表时执行 `source /docker-entrypoint-initdb.d/003-inventory.sql`。修改 Compose 中的初始化密码也不会更改已有数据库用户的密码。

参考：[MySQL 官方镜像说明](https://hub.docker.com/_/mysql)、[GORM Gen 文档](https://gorm.io/gen/)。

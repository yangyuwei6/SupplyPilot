# SupplyPilot 产品需求文档

## 产品目标




## 目录架构

目录树记录当前的源码、配置和模块接通状态。新增模块或调整目录时，同步更新这一节。

```text
SupplyPilot/
├── backend/                          # Go 业务后端，已接通商品、仓库、库存、销售和采购 API
│   ├── cmd/
│   │   ├── gen/generate.go           # GORM Gen 入口
│   │   └── server/main.go            # 服务启动和依赖装配
│   ├── internal/
│   │   ├── apierrors/errors.go        # 应用错误定义
│   │   ├── biz/
│   │   │   ├── product.go           # 商品业务用例
│   │   │   ├── warehouse.go         # 仓库业务用例
│   │   │   ├── inventory.go         # 库存及调拨业务用例
│   │   │   ├── sales.go             # 销售订单及出库业务用例
│   │   │   └── procurement.go       # 采购订单及收货业务用例
│   │   ├── config/config.go          # 配置加载
│   │   ├── data/
│   │   │   ├── data.go               # MySQL 连接、GORM Gen 查询对象及事务
│   │   │   ├── product.go            # 商品仓储实现
│   │   │   ├── warehouse.go          # 仓库仓储实现
│   │   │   ├── inventory.go          # 库存及调拨仓储实现
│   │   │   ├── sales.go              # 销售仓储实现
│   │   │   ├── procurement.go        # 采购仓储实现
│   │   │   ├── model/                # GORM Gen 生成的模型
│   │   │   │   ├── products.gen.go
│   │   │   │   ├── inventory_movements.gen.go
│   │   │   │   ├── inventory_transfer_details.gen.go
│   │   │   │   ├── inventory_transfers.gen.go
│   │   │   │   ├── inventories.gen.go
│   │   │   │   ├── sales_order_details.gen.go
│   │   │   │   ├── sales_orders.gen.go
│   │   │   │   ├── purchase_order_details.gen.go
│   │   │   │   ├── purchase_orders.gen.go
│   │   │   │   └── warehouses.gen.go
│   │   │   └── query/                # GORM Gen 生成的查询
│   │   │       ├── gen.go
│   │   │       ├── products.gen.go
│   │   │       ├── inventory_movements.gen.go
│   │   │       ├── inventory_transfer_details.gen.go
│   │   │       ├── inventory_transfers.gen.go
│   │   │       ├── inventories.gen.go
│   │   │       ├── sales_order_details.gen.go
│   │   │       ├── sales_orders.gen.go
│   │   │       ├── purchase_order_details.gen.go
│   │   │       ├── purchase_orders.gen.go
│   │   │       └── warehouses.gen.go
│   │   ├── dto/
│   │   │   ├── product.go           # 商品请求、响应及 Gin 绑定规则
│   │   │   ├── warehouse.go         # 仓库请求、响应及 Gin 绑定规则
│   │   │   ├── inventory.go         # 库存请求、响应及 Gin 绑定规则
│   │   │   ├── sales.go             # 销售请求、响应及 Gin 绑定规则
│   │   │   └── procurement.go       # 采购请求、响应及 Gin 绑定规则
│   │   ├── handler/
│   │   │   ├── errors.go             # 共用的 HTTP 错误响应
│   │   │   ├── product.go            # 商品 HTTP 接口
│   │   │   ├── warehouse.go          # 仓库 HTTP 接口
│   │   │   ├── inventory.go          # 库存及调拨 HTTP 接口
│   │   │   ├── sales.go              # 销售 HTTP 接口
│   │   │   └── procurement.go        # 采购 HTTP 接口
│   │   ├── repo/
│   │   │   ├── product.go           # 商品仓储接口
│   │   │   ├── warehouse.go         # 仓库仓储接口
│   │   │   ├── inventory.go         # 库存及调拨仓储接口
│   │   │   ├── sales.go             # 销售仓储接口
│   │   │   └── procurement.go       # 采购仓储接口
│   │   └── router/router.go          # Gin 路由注册
│   ├── configs/config.yaml
│   ├── migrations/
│   │   ├── product.sql               # 商品表建表脚本
│   │   ├── warehouse.sql             # 仓库表建表脚本
│   │   ├── inventory.sql             # 库存、调拨及流水建表脚本
│   │   ├── sales.sql                 # 销售建表及流水关联脚本
│   │   └── procurement.sql           # 采购建表及流水关联脚本
│   ├── go.mod
│   └── go.sum
├── agent/                            # Python Agent 目录骨架
│   ├── app/
│   │   ├── main.py
│   │   ├── agent/                    # 流程、状态和节点占位
│   │   ├── clients/                  # 后端客户端占位
│   │   ├── config/                   # 配置占位
│   │   ├── memory/                   # 历史记录读写占位
│   │   ├── planning/                 # 方案生成和评估占位
│   │   ├── runtime/                  # 任务运行占位
│   │   └── tools/                    # 业务工具占位
│   ├── tests/                        # 测试目录占位
│   ├── pyproject.toml
│   └── .env.example
├── frontend/                         # 前端目录占位
├── docs/
│   └── SupplyPilot.md                # 产品需求文档
├── docker-compose.yml                # 本地 MySQL
├── README.md
└── .gitignore
```

## Product 模块

建表语句

```sql
-- 商品信息表
CREATE TABLE products (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '商品主键ID',
    sku_code VARCHAR(64) NOT NULL COMMENT 'SKU唯一编码',
    name VARCHAR(128) NOT NULL COMMENT '商品名称',
    category VARCHAR(64) NOT NULL COMMENT '商品分类',
    unit VARCHAR(16) NOT NULL COMMENT '商品计量单位，例如件、箱、台',
    unit_cost DECIMAL(12, 2) NOT NULL DEFAULT 0.00 COMMENT '商品单位基础采购成本',
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '商品状态：1-启用，2-停用',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '最后更新时间',

    PRIMARY KEY (id),
    UNIQUE KEY uk_sku_code (sku_code),
    KEY idx_name (name),
    KEY idx_category (category),

    CONSTRAINT chk_products_unit_cost CHECK (unit_cost >= 0),
    CONSTRAINT chk_products_status CHECK (status IN (1, 2))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
COMMENT='商品基础信息表';
```

| 方法 | 路径 | 行为 | 成功响应 |
| --- | --- | --- | --- |
| POST | `/api/v1/products` | `sku_code`、`name`、`category` 和 `unit` 必填。`unit_cost` 可选，默认 `0`。新商品默认启用，SKU 编码重复返回 `409` | `201`，返回商品记录 |
| GET | `/api/v1/products` | 按 ID 升序游标分页，支持 `cursor` 和 `page_size`，默认每页 20 条，最多 100 条 | `200`，返回 `items`、`next_cursor` 和 `has_more` |
| GET | `/api/v1/products/:id` | 按 ID 查询商品。商品不存在时返回 `404` | `200`，返回商品记录 |
| PUT | `/api/v1/products/:id` | 部分更新 `name`、`category`、`unit`、`unit_cost` 和 `status`。省略的字段保留原值，`unit_cost` 可显式设为 `0` | `204` |
| DELETE | `/api/v1/products/:id` | 按 ID 删除商品。商品不存在时返回 `404`，被库存记录、销售明细或采购明细引用时返回 `409` | `204` |





## Warehouse 模块

仓库模块维护编码、名称、区域和启停状态。仓库编码在创建时确定。库存余额、调拨单、销售单和采购单通过仓库 ID 关联。

建表语句

```sql
-- 仓库信息表
CREATE TABLE warehouses (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '仓库主键ID',
    warehouse_code VARCHAR(64) NOT NULL COMMENT '仓库唯一编码',
    name VARCHAR(128) NOT NULL COMMENT '仓库名称',
    region VARCHAR(64) NOT NULL DEFAULT '' COMMENT '仓库所在区域，例如华东',
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '仓库状态：1-启用，2-停用',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '最后更新时间',

    PRIMARY KEY (id),
    UNIQUE KEY uk_warehouse_code (warehouse_code),

    CONSTRAINT chk_warehouses_status CHECK (status IN (1, 2))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
COMMENT='仓库基础信息表';
```

| 方法 | 路径 | 行为 | 成功响应 |
| --- | --- | --- | --- |
| POST | `/api/v1/warehouses` | `warehouse_code` 和 `name` 必填，`region` 可选。新仓库默认启用，编码重复返回 `409` | `201`，返回仓库记录 |
| GET | `/api/v1/warehouses` | `status` 必填，按状态筛选后按 ID 升序分页 | `200`，返回 `items`、`next_cursor` 和 `has_more` |
| GET | `/api/v1/warehouses/:id` | 按 ID 查询仓库，停用后仍可查询。仓库不存在时返回 `404` | `200`，返回仓库记录 |
| PUT | `/api/v1/warehouses/:id` | 部分更新 `name`、`region` 和 `status`。省略的字段保留原值，传 `region: ""` 可以清空区域 | `204` |



## Inventory 模块

Inventory 管理仓库的实物库存、调拨预留和库存变动流水。接口支持登记期初库存、查询余额、创建调拨，以及整单出库、收货和取消。销售出库和采购入库共用库存余额和流水。一张调拨单对应一对源仓和目标仓，可以包含多个 SKU。数量按商品基本计量单位记录。

建表语句

以下是应用库存、销售和采购迁移后的表结构。销售和采购迁移分别把各自的明细关联加入库存流水表。 [库存建表脚本](../backend/migrations/inventory.sql) · [销售迁移脚本](../backend/migrations/sales.sql) · [采购迁移脚本](../backend/migrations/procurement.sql)

```sql
-- 仓库库存表
CREATE TABLE inventories (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '库存记录主键ID',
    warehouse_id BIGINT UNSIGNED NOT NULL COMMENT '仓库ID',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '商品ID',
    on_hand_qty BIGINT NOT NULL DEFAULT 0 COMMENT '仓内实物量，包含已预留量',
    reserved_qty BIGINT NOT NULL DEFAULT 0 COMMENT '已预留量',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '最后更新时间',

    PRIMARY KEY (id),
    UNIQUE KEY uk_inventories_warehouse_product (warehouse_id, product_id),
    KEY idx_inventories_product_id (product_id, id),

    CONSTRAINT chk_inventories_quantity CHECK (reserved_qty >= 0 AND on_hand_qty >= reserved_qty)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
COMMENT='仓库SKU库存余额表';

-- 库存调拨单
CREATE TABLE inventory_transfers (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '调拨单主键ID',
    request_id VARCHAR(64) COLLATE utf8mb4_0900_bin NOT NULL COMMENT '创建调拨单的请求编号，用于防止重复提交',
    from_warehouse_id BIGINT UNSIGNED NOT NULL COMMENT '源仓库ID',
    to_warehouse_id BIGINT UNSIGNED NOT NULL COMMENT '目标仓库ID',
    status VARCHAR(16) COLLATE utf8mb4_0900_bin NOT NULL DEFAULT 'reserved' COMMENT '调拨状态：reserved-已预留，in_transit-在途，received-已收货，cancelled-已取消',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '最后更新时间',

    PRIMARY KEY (id),
    UNIQUE KEY uk_inventory_transfers_request_id (request_id),
    KEY idx_inventory_transfers_status_id (status, id),

    CONSTRAINT chk_inventory_transfers_distinct_warehouses CHECK (from_warehouse_id <> to_warehouse_id),
    CONSTRAINT chk_inventory_transfers_status CHECK (status IN ('reserved', 'in_transit', 'received', 'cancelled'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
COMMENT='跨仓库存调拨单';

-- 库存调拨单商品明细
CREATE TABLE inventory_transfer_details (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '调拨明细主键ID',
    transfer_id BIGINT UNSIGNED NOT NULL COMMENT '调拨单ID',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '商品ID',
    quantity BIGINT NOT NULL COMMENT '计划调拨量',

    PRIMARY KEY (id),
    UNIQUE KEY uk_inventory_transfer_details_transfer_product (transfer_id, product_id),
    KEY idx_inventory_transfer_details_product_id (product_id),

    CONSTRAINT chk_inventory_transfer_details_quantity CHECK (quantity > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
COMMENT='库存调拨单商品明细表';

-- 实物库存流水
CREATE TABLE inventory_movements (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '库存流水主键ID',
    warehouse_id BIGINT UNSIGNED NOT NULL COMMENT '变动仓库ID',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '商品ID',
    transfer_item_id BIGINT UNSIGNED NULL COMMENT '调拨明细ID，仅调拨流水填写',
    sales_order_detail_id BIGINT UNSIGNED NULL COMMENT '销售明细ID，仅销售出库流水填写',
    purchase_order_detail_id BIGINT UNSIGNED NULL COMMENT '采购明细ID，仅采购入库流水填写',
    request_id VARCHAR(64) COLLATE utf8mb4_0900_bin NULL COMMENT '期初入库请求编号，仅期初入库流水填写',
    action VARCHAR(24) COLLATE utf8mb4_0900_bin NOT NULL COMMENT '业务动作：opening_receipt-期初入库，transfer_dispatch-调拨出库，transfer_receive-调拨收货，sales_ship-销售出库，purchase_receive-采购入库',
    quantity_delta BIGINT NOT NULL COMMENT '实物库存变动量，入库为正，出库为负',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '流水记账时间',

    PRIMARY KEY (id),
    UNIQUE KEY uk_inventory_movements_request_id (request_id),
    UNIQUE KEY uk_inventory_movements_item_action (transfer_item_id, action),
    UNIQUE KEY uk_inventory_movements_sales_order_detail (sales_order_detail_id),
    UNIQUE KEY uk_inventory_movements_purchase_order_detail (purchase_order_detail_id),
    KEY idx_inventory_movements_warehouse_product_id (warehouse_id, product_id, id),
    KEY idx_inventory_movements_product_id (product_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
COMMENT='实物库存增减流水表';
```

查询时计算可用量 `available_qty = on_hand_qty - reserved_qty`。

各表通过 ID 关联。期初入库和调拨建单时校验商品、仓库是否存在，源仓与目标仓必须不同。同一商品在一张调拨单里只出现一次。期初入库、调拨出库、调拨收货、销售出库和采购入库分别以对应的 `action` 记流水。

商品删除与新增库存、销售或采购引用在事务中锁定同一条商品记录。删除前检查库存余额、调拨明细、库存流水、销售明细和采购明细的引用。有历史引用的商品可通过更新状态停用。

### 调拨流程

| 动作 | 调拨状态 | 库存变化 |
| --- | --- | --- |
| 创建调拨 | `reserved` | 逐行检查源仓可用量，整单一次性增加预留量。任一 SKU 不足时整单失败。 |
| 出库 | `reserved` → `in_transit` | 按整单明细扣减源仓实物量和预留量，逐行写入出库流水。 |
| 收货 | `in_transit` → `received` | 目标仓核对整单商品与数量后一次确认，按明细增加目标仓实物量并写入入库流水。首次入库时创建该 SKU 的目标仓余额。 |
| 取消 | `reserved` → `cancelled` | 逐行释放源仓预留量。 |

调拨预留由调拨单状态和明细确定。创建和取消只改变预留量，实物流水在确认出库、收货时写入。销售出库从可用库存直接扣减实物量，采购入库增加收货仓实物量，两种操作均保留原有预留量。

库存余额、单据状态和对应流水在同一事务里提交。调拨预留和销售扣减都在更新余额的 SQL 中检查可用量。调拨单处于 `in_transit` 时，每条明细的在途量为 `quantity`，其余状态的在途量为 `0`。

### API

| 方法 | 路径 | 行为 | 成功响应 |
| --- | --- | --- | --- |
| GET | `/api/v1/inventory` | 查询库存余额和可用量，支持 `warehouse_id`、`product_id` 筛选和 ID 游标分页。只返回已有余额记录，缺少记录的组合可按库存 `0` 处理 | `200`，返回 `items`、`next_cursor` 和 `has_more` |
| POST | `/api/v1/inventory/receipts` | 登记期初入库。提交 `request_id`、`warehouse_id`、`product_id` 和正数 `quantity`，写入余额与流水 | 首次 `201`、相同请求重试 `200`，返回入库流水 |
| POST | `/api/v1/inventory/transfers` | 提交 `request_id`、`from_warehouse_id`、`to_warehouse_id` 和 `items`。每条明细包含 `product_id` 与正数 `quantity`，至少一条。任一 SKU 库存不足时返回 `409`。 | `200`，返回调拨单和明细 |
| GET | `/api/v1/inventory/transfers` | 按调拨单 ID 游标分页，可按 `status` 筛选。`status=in_transit` 用于查看在途调拨 | `200`，返回 `items`、`next_cursor` 和 `has_more`，每张调拨单包含明细 |
| GET | `/api/v1/inventory/transfers/:id` | 查询调拨单、明细及当前状态。 | `200`，返回调拨单和明细 |
| POST | `/api/v1/inventory/transfers/:id/dispatch` | 确认整单从源仓出库。 | `200`，返回更新后的调拨单和明细 |
| POST | `/api/v1/inventory/transfers/:id/receive` | 确认整单到目标仓收货。 | `200`，返回更新后的调拨单和明细 |
| POST | `/api/v1/inventory/transfers/:id/cancel` | 取消尚未出库的调拨并释放预留。 | `200`，返回更新后的调拨单和明细 |

库存和调拨列表的 `page_size` 默认 20，最多 100。详情和动作接口遇到不存在的调拨单时返回 `404`。

期初入库和创建调拨用 `request_id` 唯一键防重复。相同编号和参数重试时返回已有记录及 `200`，编号相同但参数不同返回 `409`。重复确认已完成的出库、收货或取消时返回当前调拨单及明细，状态码为 `200`，库存变动只记一次。已收货的单据重试出库也返回当前结果。其他状态冲突返回 `409`。

## Sales 模块

销售模块维护销售单和商品明细。每张单对应一个履约仓库，可以包含多个 SKU，同一个商品在一张单里只出现一次。创建订单时记录需求，即使库存不足也可以进入待出库状态。确认出库时按整单扣库存。

建表语句

```sql
-- 销售订单表
CREATE TABLE sales_orders (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '销售订单主键ID',
    order_no VARCHAR(64) COLLATE utf8mb4_0900_bin NOT NULL COMMENT '销售订单唯一编号',
    warehouse_id BIGINT UNSIGNED NOT NULL COMMENT '履约仓库ID',
    status VARCHAR(16) COLLATE utf8mb4_0900_bin NOT NULL DEFAULT 'pending' COMMENT '销售状态：pending-待出库，shipped-已出库，cancelled-已取消',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    shipped_at DATETIME NULL COMMENT '整单出库时间，用于统计销量',

    PRIMARY KEY (id),
    UNIQUE KEY uk_sales_orders_order_no (order_no),
    KEY idx_sales_orders_status_id (status, id),
    KEY idx_sales_orders_warehouse_id (warehouse_id, id),
    KEY idx_sales_orders_shipped_at (shipped_at),
    CONSTRAINT chk_sales_orders_status CHECK (status IN ('pending', 'shipped', 'cancelled'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
COMMENT='销售订单表';

-- 销售订单商品明细表
CREATE TABLE sales_order_details (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '销售明细主键ID',
    order_id BIGINT UNSIGNED NOT NULL COMMENT '销售订单ID',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '商品ID',
    quantity BIGINT NOT NULL COMMENT '订购数量，按商品基本计量单位记录',

    PRIMARY KEY (id),
    UNIQUE KEY uk_sales_order_details_order_product (order_id, product_id),
    KEY idx_sales_order_details_product_id (product_id),
    CONSTRAINT chk_sales_order_details_quantity CHECK (quantity > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
COMMENT='销售订单商品明细表';
```

销售出库复用 Inventory 的 `inventories` 和 `inventory_movements`。`sales.sql` 同时为库存流水添加 `sales_order_detail_id` 和唯一键，完整结构见 Inventory 模块。 [销售迁移脚本](../backend/migrations/sales.sql)

### 销售流程

| 动作 | 销售单状态 | 库存变化 |
| --- | --- | --- |
| 创建 | `pending` | 记录订单和需求，库存余额保持原值。 |
| 出库 | `pending` → `shipped` | 逐条检查可用库存，整单扣减履约仓的实物库存并记录出库流水，写入 `shipped_at`。 |
| 取消 | `pending` → `cancelled` | 更新订单状态，库存余额保持原值。 |

确认出库先锁定订单并检查状态，再按商品 ID 顺序扣减库存。Sales 更新订单状态，Inventory 更新库存并记录流水，两者共用同一个 MySQL 事务。任一 SKU 可用量不足时，整单回滚，订单保持 `pending`。调拨已预留的库存仍归对应调拨单使用。

Agent 可按 `status=pending` 查询当前需求，也可按出库时间查询历史销量。销量只统计已出库订单，按仓库和 SKU 汇总。

### API

| 方法 | 路径 | 行为 | 成功响应 |
| --- | --- | --- | --- |
| POST | `/api/v1/sales/orders` | 提交 `order_no`、`warehouse_id` 和 `items`。至少一条明细，每条包含 `product_id` 和正数 `quantity`。仓库或商品不存在时返回 `404` | `200`，返回销售单和明细 |
| GET | `/api/v1/sales/orders` | 按 ID 升序游标分页。可按 `warehouse_id`、`status` 筛选，支持 `cursor` 和 `page_size` | `200`，返回 `items`、`next_cursor` 和 `has_more`，每张单包含明细 |
| GET | `/api/v1/sales/orders/:id` | 查询销售单和明细。订单不存在时返回 `404` | `200`，返回销售单和明细 |
| POST | `/api/v1/sales/orders/:id/ship` | 确认整单出库。库存不足或订单状态冲突时返回 `409` | `200`，返回销售单和明细 |
| POST | `/api/v1/sales/orders/:id/cancel` | 取消待出库订单。取消已出库订单时返回 `409` | `200`，返回销售单和明细 |
| GET | `/api/v1/sales/summary` | `from` 和 `to` 必填，使用 RFC3339 时间，按 `from <= shipped_at < to` 统计。可按 `warehouse_id`、`product_id` 筛选 | `200`，返回 `items`，每项包含 `warehouse_id`、`product_id` 和 `sold_qty` |

`order_no` 用于防止重复建单。相同单号、仓库和明细重试时返回已有订单及 `200`，明细顺序可以不同。相同单号提交不同内容时返回 `409`。重复确认已出库订单或重复取消已取消订单时返回当前订单及 `200`，库存变动只记一次。

## Procurement 模块

采购模块记录供应商名称、收货仓库、预计到货时间和商品明细。每张采购单对应一个收货仓库，可以包含多个 SKU，同一 SKU 在一张单里只出现一次。建单时校验仓库和商品是否存在，确认整单收货后增加库存。

建表语句

```sql
-- 采购订单表
CREATE TABLE purchase_orders (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '采购订单主键ID',
    order_no VARCHAR(64) COLLATE utf8mb4_0900_bin NOT NULL COMMENT '采购订单唯一编号',
    warehouse_id BIGINT UNSIGNED NOT NULL COMMENT '收货仓库ID',
    supplier_name VARCHAR(128) NOT NULL COMMENT '供应商名称',
    status VARCHAR(16) COLLATE utf8mb4_0900_bin NOT NULL DEFAULT 'pending' COMMENT '采购状态：pending-待收货，received-已收货，cancelled-已取消',
    expected_at DATETIME NOT NULL COMMENT '预计到货时间',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    received_at DATETIME NULL COMMENT '整单收货时间',

    PRIMARY KEY (id),
    UNIQUE KEY uk_purchase_orders_order_no (order_no),
    KEY idx_purchase_orders_status_id (status, id),
    KEY idx_purchase_orders_warehouse_id (warehouse_id, id),
    CONSTRAINT chk_purchase_orders_status CHECK (status IN ('pending', 'received', 'cancelled'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
COMMENT='采购订单表';

-- 采购订单商品明细表
CREATE TABLE purchase_order_details (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '采购明细主键ID',
    order_id BIGINT UNSIGNED NOT NULL COMMENT '采购订单ID',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '商品ID',
    quantity BIGINT NOT NULL COMMENT '采购数量，按商品基本计量单位记录',
    unit_price DECIMAL(12, 2) NOT NULL COMMENT '本单商品采购单价',

    PRIMARY KEY (id),
    UNIQUE KEY uk_purchase_order_details_order_product (order_id, product_id),
    KEY idx_purchase_order_details_product_id (product_id),
    CONSTRAINT chk_purchase_order_details_quantity CHECK (quantity > 0),
    CONSTRAINT chk_purchase_order_details_price CHECK (unit_price >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
COMMENT='采购订单商品明细表';

-- 库存流水关联采购订单明细
ALTER TABLE inventory_movements
    ADD COLUMN purchase_order_detail_id BIGINT UNSIGNED NULL COMMENT '采购明细ID，仅采购入库流水填写' AFTER sales_order_detail_id,
    ADD UNIQUE KEY uk_inventory_movements_purchase_order_detail (purchase_order_detail_id),
    MODIFY COLUMN action VARCHAR(24) COLLATE utf8mb4_0900_bin NOT NULL COMMENT '业务动作：opening_receipt-期初入库，transfer_dispatch-调拨出库，transfer_receive-调拨收货，sales_ship-销售出库，purchase_receive-采购入库';
```

采购入库复用 Inventory 的 `inventories` 和 `inventory_movements`。每条采购明细用 `purchase_order_detail_id` 关联一条 `purchase_receive` 流水，唯一键防止同一条明细重复记账。完整库存流水表见 Inventory 模块。 [采购迁移脚本](../backend/migrations/procurement.sql)

### 采购流程

| 动作 | 采购单状态 | 库存变化 |
| --- | --- | --- |
| 创建 | `pending` | 记录采购计划和预计到货时间，库存余额保持原值。 |
| 调整预计到货时间 | `pending` → `pending` | 更新 `expected_at`，库存余额保持原值。 |
| 收货 | `pending` → `received` | 写入 `received_at`，按整单明细增加收货仓实物量并记录入库流水。该仓库首次收到某个 SKU 时创建它的库存记录，已有预留量保持原值。 |
| 取消 | `pending` → `cancelled` | 更新订单状态，库存余额保持原值。 |

确认收货时，Procurement 先把待收货订单更新为已收货，Inventory 再按商品 ID 顺序增加库存并写入流水。订单状态、余额和流水在同一个 MySQL 事务里提交。任一明细入库失败时整单回滚，订单保持 `pending`。

### API

| 方法 | 路径 | 行为 | 成功响应 |
| --- | --- | --- | --- |
| POST | `/api/v1/procurement/orders` | 提交 `order_no`、`warehouse_id`、`supplier_name`、`expected_at` 和 `items`。至少一条明细，每条包含 `product_id`、正整数 `quantity` 和最多两位小数的非负 `unit_price`。仓库或商品不存在时返回 `404` | `200`，返回采购单和明细 |
| GET | `/api/v1/procurement/orders` | 按 ID 升序游标分页。可按 `warehouse_id`、`status` 筛选，支持 `cursor` 和 `page_size`。默认每页 20 条，最多 100 条 | `200`，返回 `items`、`next_cursor` 和 `has_more`，每张单包含明细 |
| GET | `/api/v1/procurement/orders/:id` | 按 ID 查询采购单和明细 | `200`，返回采购单和明细 |
| PUT | `/api/v1/procurement/orders/:id` | 修改待收货订单的 `expected_at`。已收货或已取消时返回 `409` | `200`，返回更新后的采购单和明细 |
| POST | `/api/v1/procurement/orders/:id/receive` | 确认整单收货。已取消时返回 `409` | `200`，返回已收货的采购单和明细 |
| POST | `/api/v1/procurement/orders/:id/cancel` | 取消待收货订单。已收货时返回 `409` | `200`，返回已取消的采购单和明细 |

`expected_at` 接收 RFC3339 时间，按秒保存。按 ID 操作时，订单不存在返回 `404`。请求字段校验失败或同一商品重复出现在一张单里时返回 `400`。

`order_no` 用于防止重复建单。相同单号重试时，仓库、供应商名称、预计到货时间和各商品明细都与当前订单一致则返回已有订单及 `200`，明细顺序不限。单号相同但内容不一致时返回 `409`。重复确认已收货订单或重复取消已取消订单时返回当前订单及 `200`，每条采购明细只入账一次。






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
    transfer_item_id BIGINT UNSIGNED NULL COMMENT '调拨明细ID，期初入库为空',
    request_id VARCHAR(64) COLLATE utf8mb4_0900_bin NULL COMMENT '期初入库请求编号，调拨流水为空',
    action VARCHAR(24) COLLATE utf8mb4_0900_bin NOT NULL COMMENT '业务动作：opening_receipt-期初入库，transfer_dispatch-调拨出库，transfer_receive-调拨收货',
    quantity_delta BIGINT NOT NULL COMMENT '实物库存变动量，入库为正，出库为负',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '流水记账时间',

    PRIMARY KEY (id),
    UNIQUE KEY uk_inventory_movements_request_id (request_id),
    UNIQUE KEY uk_inventory_movements_item_action (transfer_item_id, action),
    KEY idx_inventory_movements_warehouse_product_id (warehouse_id, product_id, id),
    KEY idx_inventory_movements_product_id (product_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
COMMENT='实物库存增减流水表';

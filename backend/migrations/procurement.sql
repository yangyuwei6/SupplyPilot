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

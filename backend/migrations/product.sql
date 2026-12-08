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
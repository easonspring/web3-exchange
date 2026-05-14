-- Web3 Exchange 数据库 Schema
-- MySQL 8.0+

-- ─── 资金系统 ─────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS accounts (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id     BIGINT NOT NULL,
    account_type TINYINT NOT NULL COMMENT '1=现货 2=合约 3=资金',
    status      TINYINT NOT NULL DEFAULT 1,
    created_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    UNIQUE KEY uk_user_type (user_id, account_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS balances (
    id        BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id   BIGINT NOT NULL,
    currency  VARCHAR(20) NOT NULL,
    account_type TINYINT NOT NULL COMMENT '1=现货 2=合约 3=资金',
    available DECIMAL(40,10) NOT NULL DEFAULT 0,
    frozen    DECIMAL(40,10) NOT NULL DEFAULT 0,
    version   INT NOT NULL DEFAULT 0 COMMENT '乐观锁',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    UNIQUE KEY uk_user_currency_type (user_id, currency, account_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ─── 订单与撮合 ─────────────────────────────────────────

CREATE TABLE IF NOT EXISTS orders (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    order_id     VARCHAR(40) NOT NULL COMMENT '业务订单号',
    user_id      BIGINT NOT NULL,
    symbol       VARCHAR(20) NOT NULL,
    side         TINYINT NOT NULL COMMENT '1=buy -1=sell',
    order_type   TINYINT NOT NULL COMMENT '1=limit 2=market 3=stop',
    price        DECIMAL(40,10) NOT NULL,
    quantity     DECIMAL(40,10) NOT NULL,
    filled_qty   DECIMAL(40,10) NOT NULL DEFAULT 0,
    remain_qty   DECIMAL(40,10) NOT NULL DEFAULT 0,
    status       TINYINT NOT NULL DEFAULT 0 COMMENT '0=pending 1=open 2=filled 3=partial 4=cancelled 5=rejected',
    account_type TINYINT NOT NULL DEFAULT 1,
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    UNIQUE KEY uk_order_id (order_id),
    KEY idx_user_id (user_id),
    KEY idx_symbol_status (symbol, status),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS trades (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    trade_id     VARCHAR(40) NOT NULL,
    taker_order_id VARCHAR(40) NOT NULL,
    maker_order_id VARCHAR(40) NOT NULL,
    symbol       VARCHAR(20) NOT NULL,
    side         TINYINT NOT NULL,
    price        DECIMAL(40,10) NOT NULL,
    quantity     DECIMAL(40,10) NOT NULL,
    taker_fee    DECIMAL(40,10) NOT NULL DEFAULT 0,
    maker_fee    DECIMAL(40,10) NOT NULL DEFAULT 0,
    trade_time   DATETIME(3) NOT NULL,
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    UNIQUE KEY uk_trade_id (trade_id),
    KEY idx_symbol_time (symbol, trade_time),
    KEY idx_taker (taker_order_id),
    KEY idx_maker (maker_order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ─── 账本系统 ─────────────────────────────────────────

CREATE TABLE IF NOT EXISTS journal_entries (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    txn_id       VARCHAR(40) NOT NULL COMMENT '全局唯一事务ID',
    user_id      BIGINT NOT NULL,
    currency     VARCHAR(20) NOT NULL,
    account_type TINYINT NOT NULL,
    debit        DECIMAL(40,10) NOT NULL DEFAULT 0,
    credit       DECIMAL(40,10) NOT NULL DEFAULT 0,
    balance_after DECIMAL(40,10) NOT NULL COMMENT '余额快照',
    biz_type     VARCHAR(40) NOT NULL COMMENT '业务类型',
    biz_id       VARCHAR(40) NOT NULL COMMENT '业务ID',
    remark       VARCHAR(255) DEFAULT '',
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    KEY idx_txn_id (txn_id),
    KEY idx_user_id (user_id),
    KEY idx_biz (biz_type, biz_id),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ─── 多链钱包 ─────────────────────────────────────────

CREATE TABLE IF NOT EXISTS wallet_addresses (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id      BIGINT NOT NULL,
    chain_id     VARCHAR(20) NOT NULL,
    address      VARCHAR(100) NOT NULL,
    hd_path      VARCHAR(100) NOT NULL COMMENT 'BIP44 派生路径',
    index_no     INT NOT NULL COMMENT '派生索引',
    status       TINYINT NOT NULL DEFAULT 1,
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    UNIQUE KEY uk_chain_address (chain_id, address),
    KEY idx_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS deposits (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id      BIGINT NOT NULL,
    chain_id     VARCHAR(20) NOT NULL,
    tx_hash      VARCHAR(100) NOT NULL,
    from_address VARCHAR(100) NOT NULL,
    to_address   VARCHAR(100) NOT NULL,
    currency     VARCHAR(20) NOT NULL,
    amount       DECIMAL(40,10) NOT NULL,
    confirmations BIGINT NOT NULL DEFAULT 0,
    required_confirmations BIGINT NOT NULL,
    status       TINYINT NOT NULL DEFAULT 0 COMMENT '0=pending 1=confirmed 2=collected',
    collected_tx_hash VARCHAR(100) DEFAULT '',
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    confirmed_at DATETIME(3) DEFAULT NULL,
    UNIQUE KEY uk_tx_hash (chain_id, tx_hash),
    KEY idx_user_id (user_id),
    KEY idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS withdraws (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id      BIGINT NOT NULL,
    chain_id     VARCHAR(20) NOT NULL,
    address      VARCHAR(100) NOT NULL,
    currency     VARCHAR(20) NOT NULL,
    amount       DECIMAL(40,10) NOT NULL,
    fee          DECIMAL(40,10) NOT NULL,
    tx_hash      VARCHAR(100) DEFAULT '',
    status       TINYINT NOT NULL DEFAULT 0 COMMENT '0=pending 1=signing 2=broadcast 3=confirmed 4=failed',
    signed_tx    TEXT DEFAULT NULL COMMENT '签名后的交易hex',
    risk_check   TINYINT NOT NULL DEFAULT 0 COMMENT '0=pass 1=reject',
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    KEY idx_user_id (user_id),
    KEY idx_status (status),
    KEY idx_tx_hash (tx_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ─── 价格体系 ─────────────────────────────────────────

CREATE TABLE IF NOT EXISTS price_ticks (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    symbol       VARCHAR(20) NOT NULL,
    price_type   TINYINT NOT NULL COMMENT '1=index 2=mark 3=last',
    price        DECIMAL(40,10) NOT NULL,
    source       VARCHAR(40) DEFAULT '' COMMENT '数据来源',
    timestamp    DATETIME(3) NOT NULL,
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    KEY idx_symbol_type_time (symbol, price_type, timestamp),
    KEY idx_timestamp (timestamp)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS funding_rates (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    symbol       VARCHAR(20) NOT NULL,
    rate         DECIMAL(20,10) NOT NULL,
    period       INT NOT NULL COMMENT '资金费率周期(小时)',
    settle_time  DATETIME(3) NOT NULL,
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    KEY idx_symbol_time (symbol, settle_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ─── 风控系统 ─────────────────────────────────────────

CREATE TABLE IF NOT EXISTS risk_rules (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    name         VARCHAR(100) NOT NULL,
    rule_type    VARCHAR(40) NOT NULL COMMENT 'volume_limit/rate_limit/blacklist/whitelist',
    params       JSON NOT NULL,
    priority     INT NOT NULL DEFAULT 0,
    enabled      TINYINT NOT NULL DEFAULT 1,
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS risk_events (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    event_type   VARCHAR(40) NOT NULL COMMENT 'order/withdraw/transfer/forced_liquidation',
    user_id      BIGINT NOT NULL,
    risk_level   TINYINT NOT NULL COMMENT '0=low 1=medium 2=high',
    rule_id      BIGINT DEFAULT NULL,
    detail       JSON NOT NULL,
    action_taken VARCHAR(40) NOT NULL COMMENT 'allow/reject/manual_review',
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    KEY idx_user_id (user_id),
    KEY idx_event_type (event_type),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ─── DEX 模式 ─────────────────────────────────────────

CREATE TABLE IF NOT EXISTS liquidity_pools (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    symbol       VARCHAR(20) NOT NULL,
    token_a      VARCHAR(20) NOT NULL,
    token_b      VARCHAR(20) NOT NULL,
    reserve_a    DECIMAL(40,10) NOT NULL DEFAULT 0,
    reserve_b    DECIMAL(40,10) NOT NULL DEFAULT 0,
    fee_rate     DECIMAL(10,6) NOT NULL DEFAULT 0.003,
    total_lp     DECIMAL(40,10) NOT NULL DEFAULT 0,
    created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    UNIQUE KEY uk_symbol (symbol)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

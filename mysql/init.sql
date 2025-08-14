CREATE DATABASE IF NOT EXISTS games;
USE games;

DROP TABLE IF EXISTS transactions;

CREATE TABLE transactions (
  tx_id        BIGINT        NOT NULL,
  occurred_at  DATETIME      NOT NULL,
  game_id      INT           NOT NULL,
  player_id    BIGINT        NOT NULL,
  amount       DECIMAL(18,6) NOT NULL,
  currency     VARCHAR(8)    NOT NULL,
  status       VARCHAR(16)   NOT NULL,
  created_at   DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (tx_id, occurred_at),
  KEY idx_occurred_at (occurred_at),
  KEY idx_player_occurred (player_id, occurred_at)
)
ENGINE=InnoDB
PARTITION BY RANGE (TO_DAYS(occurred_at)) (
  PARTITION p2025_07 VALUES LESS THAN (TO_DAYS('2025-08-01')),
  PARTITION p2025_08 VALUES LESS THAN (TO_DAYS('2025-09-01')),
  PARTITION pMAX     VALUES LESS THAN MAXVALUE
);

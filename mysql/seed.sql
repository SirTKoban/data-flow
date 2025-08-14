USE games;

INSERT INTO transactions
(tx_id, occurred_at, game_id, player_id, amount, currency, status, created_at) VALUES
(1001, '2025-07-31 23:05:00', 1, 50001, 10.00, 'USD', 'SUCCESS', NOW()),
(1002, '2025-08-01 00:15:00', 1, 50002, 20.00, 'USD', 'SUCCESS', NOW()),
(1003, '2025-08-05 09:21:00', 2, 50003, 15.50, 'USD', 'FAILED' , NOW());

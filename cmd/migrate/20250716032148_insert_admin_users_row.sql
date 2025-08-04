-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';
-- +goose StatementEnd
INSERT INTO `admin_users` (`username`, `password`, `status`) VALUES ('admin', '$2y$10$/yReZ5Tad1cKyD/dOwoY2OHpwpiiNZERJYSp6enXZZF3J1qEWNMgi', 1);
-- +goose Down
-- +goose StatementBegin
DELETE FROM  `admin_users` WHERE `username` = 'admin'
-- +goose StatementEnd

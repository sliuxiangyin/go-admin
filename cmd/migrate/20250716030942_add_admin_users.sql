-- +goose Up
-- +goose StatementBegin
CREATE TABLE `admin_users`
(
    `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `username`   VARCHAR(50)  NOT NULL UNIQUE COMMENT '用户名',
    `password`   VARCHAR(255) NOT NULL COMMENT '密码（哈希后）',
    `email`      VARCHAR(100) DEFAULT NULL COMMENT '邮箱',
    `phone`      VARCHAR(20)  DEFAULT NULL COMMENT '手机号',
    `avatar`     VARCHAR(255) DEFAULT NULL COMMENT '头像 URL',
    `status`     TINYINT(1) NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=禁用',
    `deleted_at` TIMESTAMP    DEFAULT null COMMENT '删除时间',
    `created_at` TIMESTAMP    DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP    DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='管理员用户表';



-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE admin_users;
-- +goose StatementEnd

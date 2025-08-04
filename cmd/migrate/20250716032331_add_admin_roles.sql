-- +goose Up
-- +goose StatementBegin
CREATE TABLE `admin_roles` (
                               `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
                               `name` VARCHAR(50) NOT NULL UNIQUE COMMENT '角色名称',
                               `slug` VARCHAR(50) NOT NULL UNIQUE COMMENT '角色标识（英文，用于代码中）',
                               `description` VARCHAR(255) DEFAULT NULL COMMENT '描述',
                               `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                               `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                               PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='管理员角色表';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE admin_roles;
-- +goose StatementEnd

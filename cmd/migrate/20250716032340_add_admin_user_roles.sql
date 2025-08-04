-- +goose Up
-- +goose StatementBegin
CREATE TABLE `admin_user_roles` (
                                    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
                                    `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
                                    `role_id` BIGINT UNSIGNED NOT NULL COMMENT '角色ID',
                                    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                                    PRIMARY KEY (`id`),
                                    UNIQUE KEY `user_role_unique` (`user_id`, `role_id`),
                                    CONSTRAINT `fk_user` FOREIGN KEY (`user_id`) REFERENCES `admin_users`(`id`) ON DELETE CASCADE,
                                    CONSTRAINT `fk_role` FOREIGN KEY (`role_id`) REFERENCES `admin_roles`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='管理员用户与角色关联表';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table admin_user_roles
-- +goose StatementEnd

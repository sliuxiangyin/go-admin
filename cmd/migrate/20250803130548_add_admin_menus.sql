-- +goose Up
-- +goose StatementBegin
CREATE TABLE `admin_menus` (
                            `id` bigint NOT NULL AUTO_INCREMENT,
                            `parent_id` bigint DEFAULT 0 COMMENT '父菜单ID',
                            `name` varchar(50) NOT NULL COMMENT '菜单名称',
                            `type` tinyint NOT NULL DEFAULT 1 COMMENT '类型 1目录 2菜单 3接口',
                            `path` varchar(255) DEFAULT NULL COMMENT '前端路由路径',
                            `component` varchar(255) DEFAULT NULL COMMENT '组件路径',
                            `redirect` varchar(255) DEFAULT NULL COMMENT '重定向路径',
                            `route_name` varchar(100) DEFAULT NULL COMMENT '路由name',
                            `icon` varchar(100) DEFAULT NULL COMMENT '图标',
                            `order_num` int DEFAULT 0 COMMENT '排序',
                            `is_cache` tinyint(1) DEFAULT 1 COMMENT '是否缓存',
                            `visible` tinyint(1) DEFAULT 1 COMMENT '是否显示',
                            `api_url` varchar(255) DEFAULT NULL COMMENT '后端API地址',
                            `method` varchar(10) DEFAULT NULL COMMENT 'API方法',
                            `status` tinyint(1) DEFAULT 1 COMMENT '状态',
                            `created_at` TIMESTAMP    DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                            `updated_at` TIMESTAMP    DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                            PRIMARY KEY (`id`),
                            KEY `idx_parent_id` (`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='菜单表';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE admin_menus;
-- +goose StatementEnd

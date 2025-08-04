(function () {
    const edit = function (isEdit = false) {
        return [
            {"type": "input-text", "name": "username", "label": "账号", "required": true},
            {"type": "input-password", "name": "password", "label": "密码", "required": !isEdit},
            {"type": "input-email", "name": "email", "label": "邮箱"},
            {"type": "input-text", "name": "phone", "label": "电话"},
            {
                "type": "input-image",
                "name": "avatar",
                "label": "头像",
                "receiver": "/admin/upload/image?type=avatar"
            },
            isEdit ? {
                "label": "角色",
                "type": "select",
                "name": "roles",
                "joinValues": false,
                "extractValue": true,
                "multiple": true,
                "source": "/admin/adminusers/roles",
                pipeIn: (value, data) => {
                    console.log("=====================================")
                    console.log(data)
                    console.log(value)
                    return Array.isArray(value) && value.every(item => typeof item === 'object' && item !== null)? value.map(item => item.id) : value;
                },
            } : {
                "label": "角色",
                "type": "select",
                "name": "roles",
                "joinValues": false,
                "extractValue": true,
                "multiple": true,
                "source": "/admin/adminusers/roles",
            },
            {
                "type": "select",
                "name": "status",
                "label": "状态",
                "options": [
                    {"label": "启用", "value": true}, // 与后端一致使用1/0
                    {"label": "禁用", "value": false}
                ],
                "required": true
            }
        ]
    };
    const response = {
        data: {
            "type": "page",
            "body": {
                "type": "crud",
                "api": "/admin/adminusers/lists",
                "syncLocation": true,
                "headerToolbar": [
                    {
                        "type": "button",
                        "label": "新增管理员",
                        "level": "primary",
                        "actionType": "dialog",
                        "dialog": {
                            "title": "新增管理员",
                            "body": {
                                "type": "form",
                                "api": {
                                    "method": "post",
                                    "url": "/admin/adminusers" // 对应后端创建接口（POST /admin/adminusers）
                                },
                                "body": edit()
                            }
                        }
                    }
                ],
                "filter": {
                    "title": "条件搜索",
                    "body": [
                        {
                            "type": "group",
                            "body": [
                                {
                                    "name": "username",
                                    "type": "input-text",
                                    "label": "账号",
                                    "placeholder": "输入账号搜索"
                                },
                                {
                                    "type": "select",
                                    "name": "status",
                                    "label": "状态",
                                    "options": [
                                        {"label": "全部", "value": null},
                                        {"label": "启用", "value": 1},
                                        {"label": "禁用", "value": 0}
                                    ]
                                }
                            ]
                        }
                    ],
                    "actions": [
                        {"type": "reset", "label": "重置"},
                        {"type": "submit", "level": "primary", "label": "查询"}
                    ]
                },
                "columns": [
                    {"name": "id", "label": "ID"},
                    {
                        "name": "avatar",
                        "src": "$avatar",
                        "label": "头像",
                        "type": "avatar",
                        "text": "$username",

                    },
                    {"name": "username", "label": "账号"},
                    {
                        "type": "each",
                        "label": "角色",
                        "name": "roles",
                        "items": {
                            "type": "tpl",
                            "tpl": "<span class='label label-default m-l-sm'>${name}</span> "
                        }
                    },
                    {"name": "email", "label": "邮箱"},
                    {"name": "phone", "label": "电话"},
                    {
                        "name": "status",
                        "label": "状态",
                        "type": "status",
                    },
                    {
                        "name": "created_at",
                        "label": "创建时间",
                        "type": "datetime",
                        "format": "YYYY-MM-DD HH:mm:ss" // 时间格式化
                    },
                    {
                        "name": "updated_at",
                        "label": "更新时间d",
                        "type": "datetime",
                        "format": "YYYY-MM-DD HH:mm:ss" // 时间格式化
                    },
                    {
                        "type": "operation",
                        "label": "操作",
                        "buttons": [
                            {
                                "label": "编辑",
                                "type": "button",
                                "level": "link",
                                "actionType": "dialog",
                                "dialog": {
                                    "title": "编辑用户",
                                    "body": {
                                        "type": "form",
                                        "api": {
                                            "method": "put",
                                            "url": "/admin/adminusers/${id}" // 编辑接口（需后端支持PUT /admin/adminusers/{id}）
                                        },
                                        "body": edit(true)
                                    }
                                }
                            },
                            {
                                "label": "删除",
                                "type": "button",
                                "level": "link",
                                "className": "text-danger",
                                "actionType": "ajax",
                                "confirmText": "确认要删除？",
                                // 新增：当username为admin时隐藏删除按钮
                                "visibleOn": "this.username !== 'admin'",
                                "api": {
                                    "method": "delete",
                                    "url": "/admin/adminusers/${id}", // 删除接口（需后端支持DELETE /admin/adminusers/{id}）
                                    "confirmText": "确认删除该用户？" // 删除前确认
                                }
                            }
                        ]
                    }
                ]
            }
        },
        status: 0
    }
    window.jsonpCallback && window.jsonpCallback(response);
})();
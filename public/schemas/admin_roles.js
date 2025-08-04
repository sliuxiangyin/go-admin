(function () {
    const edit = function (isEdit = false) {
        return [ 
 {"type":"input-text","name":"id","label":"ID"},

 {"type":"input-text","name":"name","label":"角色名称"},

 {"type":"input-text","name":"created_at","label":"创建时间"},
]
    };
    const response = {
        data: {
            "type": "page",
            "body": {
                "type": "crud",
                "api": "/admin/adminRoles",
                "syncLocation": true,
                "headerToolbar": [
                    {
                        "type": "button",
                        "label": "新增",
                        "level": "primary",
                        "actionType": "dialog",
                        "dialog": {
                            "title": "新增",
                            "body": {
                                "type": "form",
                                "api": {
                                    "method": "post",
                                    "url": "/admin/adminRoles" 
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
                    
 {"name":"id","label":"ID"},

 {"name":"name","label":"角色名称"},

 {"name":"created_at","label":"创建时间"},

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
                                    "title": "编辑信息",
                                    "body": {
                                        "type": "form",
                                        "api": {
                                            "method": "put",
                                            "url": "/admin/adminRoles/${id}"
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
                                    "url": "/admin/adminRoles/${id}",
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
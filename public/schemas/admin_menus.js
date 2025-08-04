(function () {
    const edit = function (isEdit = false) {
        const cols = [{"type": "input-text", "name": "icon", "label": "图标"},
            {"type": "input-number", "name": "order_num", "label": "排序", "value": 0,},]

            return {

                "type": "form",
                "id":"form",
                "api": {
                    "method": !isEdit?"post":"put",
                    "url": !isEdit?"/admin/adminMenus":"/admin/adminMenus/${id}"
                },
                "body": [
                    {
                        "name": "type",
                        "type": "radios",
                        "label": "菜单类型",
                        "value": 1,
                        "options": [
                            {"label": "目录", "value": 1},
                            {"label": "菜单", "value": 2},
                            {"label": "接口", "value": 3},
                        ]
                    },
                    {"type": "input-text", "name": "id", "label": "ID", "hidden": true},

                    // --- 修改：parent_id 改为支持搜索的select ---
                    {
                        "type": "tree-select",
                        "name": "parent_id",
                        "label": "父菜单ID",
                        "multiple": false,
                        "placeholder": "输入关键词搜索父菜单",
                        "source": "/admin/adminMenus/options" // 关联后端options接口
                    },
                    // --- 原有其他字段保持不变 ---

                    {
                        "type": "group",
                        "direction": "vertical",
                        "visibleOn": "this.type == 1",
                        "body": [
                            {"type": "input-text", "name": "name", "label": "菜单名称", "required": true},
                            {"type": "input-text", "name": "redirect", "label": "重定向路径"},
                            ...cols
                        ]
                    },
                    {
                        "type": "group",
                        "direction": "vertical",
                        "visibleOn": "this.type == 2",
                        "body": [
                            {"type": "input-text", "name": "name", "label": "菜单名称"},
                            {"type": "input-text", "name": "path", "label": "前端路由路径"},
                            {"type": "input-text", "name": "component", "label": "组件路径"},
                            {"type": "input-text", "name": "route_name", "label": "路由name"},
                            ...cols

                        ]
                    },
                    {
                        "type": "group",
                        "direction": "vertical",
                        "visibleOn": "this.type == 3",
                        "body": [
                            {"type": "input-text", "name": "name", "label": "接口名称"},
                            {
                                "type": "select",
                                "name": "api_url",
                                "label": "后端API地址",
                                "searchable": true, // 启用搜索
                                "placeholder": "输入关键词搜索",
                                "source": "/admin/adminMenus/getRoutes",
                                "sortable": true,
                                "labelField": "name",
                                "valueField": "name",
                                "onEvent": {
                                    "change": {
                                        "actions": [
                                            {
                                                "actionType": "setValue",
                                                "componentId": "select-method",
                                                "args": {
                                                    "value": "${event.data.selectedItems.method}"
                                                }
                                            }
                                        ]
                                    }
                                },

                            },
                            {"type": "input-text", "disabled":"true", "id": "select-method", "name": "method", "label": "API方法"  },
                            {"type": "input-number", "name": "order_num", "label": "排序", "value": 0,},
                        ]
                    },
                    {"type": "switch", "name": "status", "label": "状态", "onText": "启用", "offText": "禁用"}

                ]
            }
    };
    const response = {
        data: {
            "type": "page",
            "body": [
                {
                    "type": "button",
                    "label": "新增",
                    "level": "primary",
                    "actionType": "dialog",
                    "dialog": {
                        "title": "新增",
                        "body":  edit()
                    }
                },
                {
                    "type":"service",
                    "api":"/admin/adminMenus/lists",
                    "body":{
                        "type": "table",
                        "source": "$items",
                        "footable": {
                            "expand": "first"
                        },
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
                                        "id": "form_data",
                                        "api": {
                                            "method": "post",
                                            "url": "/admin/adminMenus"
                                        },
                                        "body": edit()
                                    }
                                }
                            }
                        ],
                        "columns": [
                            {"name": "id", "label": "ID",},
                            {"name": "type", "label": "类型",
                                "type": "mapping",
                                "map": {
                                    "1": "<span class='label label-info'>目录</span>",
                                    "2": "<span class='label label-success'>菜单</span>",
                                    "3": "<span class='label label-danger'>接口</span>",

                                }
                            },

                            {"name": "name", "label": "菜单名称"},


                            {"name": "path", "label": "前端路由路径"},

                            {"name": "component", "label": "组件路径"},

                            {"name": "api_url", "label": "后端API地址"},

                            {"name": "method", "label": "API方法"},

                            {"name": "status", "label": "状态"},

                            {"name": "create_time", "label": ""},

                            {"name": "update_time", "label": ""},

                            {
                                "type": "operation",
                                "label": "操作",
                                "buttons": [
                                    {
                                        "label": "添加",
                                        "type": "button",
                                        "hiddenOn": "this.type == 3",
                                        "actionType": "dialog",
                                        "dialog": {
                                            "title": "新增",
                                            "body":  edit(),
                                            "data": {
                                                "parent_id": "${id}",
                                                "type": "${type+1}",
                                                "order_num": 0,
                                            },
                                        },
                                    },
                                    {
                                        "label": "编辑",
                                        "type": "button",
                                        "actionType": "dialog",
                                        "dialog": {
                                            "title": "编辑",
                                            "body": edit(true)
                                        }
                                    },
                                    {
                                        "label": "删除",
                                        "type": "button",
                                        "level": "danger",
                                        "actionType": "ajax",
                                        "confirmText": "确认要删除？",
                                        // 新增：当username为admin时隐藏删除按钮
                                        "visibleOn": "this.username !== 'admin'",
                                        "api": {
                                            "method": "delete",
                                            "url": "/admin/adminMenus/${id}",
                                            "confirmText": "确认删除该用户？" // 删除前确认
                                        }
                                    }
                                ]
                            }
                        ]
                    }
                }
            ]
        },
        status: 0
    }
    window.jsonpCallback && window.jsonpCallback(response);
})();
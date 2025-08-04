(function () {
    const form = function (isEdit=false) {
        let items = [
            {
                "label": "ID",
                "type": "hidden",
                "disabled":true,
                "name": "id",
            },
            {
                "label": "主表",
                "type": "select",
                "name": "table_name",
                "source": "/admin/develop/tables/get",

            },
            {
                "label": "关联表",
                "type": "select",
                "name": "relation_table_name",
                "hiddenOn": "this.relationship=='Norm'",
                "source": "/admin/develop/tables/get",
            },
            {
                "label": "关联字段名称",
                "type": "input-text",
                "hiddenOn": "this.relationship=='Norm'",
                "name": "relation_field_name",
            },
            {
                "label": "类型",
                // "type": "hidden",
                "disabled":true,
                "type": "input-text",
                "name": "relationship",
            },
            {
                "type": "combo",
                "name": "extend",
                "id": "extend",
                "label": "关联条件",
                "multiLine": true,
                "hiddenOn": "this.relationship=='Norm'",
                "canAccessSuperData": true,
                "strictMode": false,
                "syncFields": [
                    "table_name",
                    "relation_table_name",
                    "relationship"
                ],
                "items": [
                    {
                        "label": "中间表",
                        "type": "select",
                        "name": "many2many",
                        "visibleOn": "this.relationship=='Many2Many'",
                        "source": "/admin/develop/tables/get",
                    },
                    ////////////////////////////////////////////////////////////////////
                    {
                        "label": "当前表的字段",
                        "type": "select",
                        "visibleOn": "this.relationship!='Many2Many'",
                        "name": "foreign_key",
                        "source": "/admin/develop/tables/fields?name=${table_name}",
                    },
                    {
                        "label": "当前表的字段",
                        "type": "select",
                        "visibleOn": "this.relationship=='Many2Many'",
                        "name": "foreign_key",
                        "source": "/admin/develop/tables/fields?name=${many2many}",
                    },
                    ////////////////////////////////////////////////////////////////////
                    {
                        "label": "目标表的字段",
                        "type": "select",
                        "visibleOn": "this.relationship!='Many2Many'",
                        "name": "references_key",
                        "source": "/admin/develop/tables/fields?name=${relation_table_name}",
                    },
                    {
                        "label": "目标表的字段",
                        "type": "select",
                        "name": "references_key",
                        "visibleOn": "this.relationship=='Many2Many'",
                        "source": "/admin/develop/tables/fields?name=${many2many}",
                    },

                ]
            }
        ]
        return {
            "type": "form",
            "api": "post:/admin/develop/associations/save",
            "reload": "crud",
            "body": items
        }
    }
    const onEvent=function (type) {
        return {
            "click": {
                "actions": [
                    {
                        "actionType": "custom",
                        "script": `event.setData({ relationship: "${type}" });`
                    },
                    {
                        "actionType": "drawer",
                        "drawer": {
                            "type": "drawer",
                            "reload": "crud",
                            "title": `新增${type}关联表`,
                            "body": form(),
                        }
                    }
                ]
            }
        };

    }
    const response = {
        data: {
            "type": "page",
            "body": {
                "id":"crud",
                "type": "crud",
                "title": "模型关联",
                "api":{
                    "url": "/admin/develop/associations/lists",
                    "method": "get",
                },
                "syncLocation": false,
                "headerToolbar": [
                    "bulkActions",
                    {
                        "label": "导出配置",
                        "type": "button",
                        "actionType": "dialog",
                    } ,
                    {
                        "type": "dropdown-button",
                        "label": "增加模型",
                        "level": "primary",
                        "buttons": [
                            {
                                "type": "button",
                                "label": "Norm",
                                "onEvent": onEvent("Norm"),
                            },
                            {
                                "type": "button",
                                "label": "HasOne",
                                "onEvent": onEvent("HasOne"),
                            },
                            {
                                "type": "button",
                                "label": "HasMany",
                                "onEvent": onEvent("HasMany"),
                            },
                            {
                                "type": "button",
                                "label": "BelongsTo",
                                "onEvent": onEvent("BelongsTo"),
                            },
                            {
                                "type": "button",
                                "label": "Many2Many",
                                "onEvent": onEvent("Many2Many"),
                            },
                        ]
                    },
                    {
                        "type": "button",
                        "label": "生成",
                        "align": "right",
                        "level": "primary",
                        "actionType": "ajax",
                        "api": {
                            "method": "post",
                            "url": "/admin/develop/generate/query",
                        },
                        "feedback": {
                            "title": "操作成功",
                            "body": "数据生成成功"
                        }
                    },

                ],
                "bulkActions": [
                    {
                        "label": "批量删除",
                        "type": "button",
                        "level": "danger",
                        "confirmText": "确定删除选中的关联关系？",
                        "actionType": "ajax",
                        "api": {
                            "method": "post",
                            "url": "/admin/develop/associations/delete",
                            "data": {
                                "ids": "${ids}"
                            }
                        },

                    }
                ],
                "primaryField": "id",
                "columns": [
                    {
                        "name": "id",
                        "label": "ID"
                    },
                    {
                        "name": "table_name",
                        "label": "主表"
                    },
                    {
                        "name": "relationship",
                        "label": "类型"
                    },
                    {
                        "name": "relation_table_name",
                        "label": "关联表"
                    },
                    {
                        "name": "relation_field_name",
                        "label": "关联字段名称"
                    },
                    {
                        "name": "extend",
                        "type":"json",
                        "label": "条件"
                    },
                    {
                        "type": "operation",
                        "label": "操作",
                        "buttons": [
                            {
                                "label": "编辑",
                                "type": "button",
                                "actionType": "drawer",
                                "drawer": {
                                    "title": "新增关联",
                                    "body": form(true)
                                }
                            },
                            {
                                "label": "删除",
                                "type": "button",
                                "level": "danger",
                                "confirmText": "确定删除该关联？",
                                "actionType": "ajax",
                                "api": {
                                    "method": "post",
                                    "url": "/admin/develop/associations/delete",
                                    "data": {
                                        "ids": [
                                            "${id}"
                                        ]
                                    }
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
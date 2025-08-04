(function () {
    const form = function (isEdit=false) {
        let items = [
            {
                "label": "ID",
                // "type": "hidden",
                "disabled":true,
                "type": "input-text",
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
                "source": "/admin/develop/tables/get",
            },
            {
                "label": "关联字段名称",
                "type": "input-text",
                "name": "relation_field_name",
            },
            {
                "label": "关联类型",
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
                    {
                        "label": "主键",
                        "type": "select",
                        "visibleOn": "this.relationship!='Many2Many'",
                        "name": "references_key",
                        "source": "/admin/develop/tables/fields?name=${table_name}",
                    },
                    {
                        "label": "主键",
                        "type": "select",
                        "name": "references_key",
                        "visibleOn": "this.relationship=='Many2Many'",
                        "source": "/admin/develop/tables/fields?name=${many2many}",
                    },
                    {
                        "label": "外键",
                        "type": "select",
                        "visibleOn": "this.relationship!='Many2Many'",
                        "name": "foreign_key",
                        "source": "/admin/develop/tables/fields?name=${relation_table_name}",
                    },
                    {
                        "label": "外键",
                        "type": "select",
                        "visibleOn": "this.relationship=='Many2Many'",
                        "name": "foreign_key",
                        "source": "/admin/develop/tables/fields?name=${many2many}",
                    },
                ]
            }
        ]
        return {
            "type": "form",
            "api": {
                "method": "post",
                "url": "/admin/develop/associations/save?id=$id",


            },
            "body": items
        }
    }

    const response = {
        data: {
            "type": "page",
            "body": {
                "type": "form",
                "api": "post:/admin/develop/curd/generate",
                "data": {
                    "model": "",
                },
                "body": [
                    {
                        "name": "page_name",
                        "label": "名称",
                        "type": "input-text",
                        "required": true,
                    },
                    {
                        "label": "选择模型",
                        "type": "select",
                        "name": "model",
                        "value":"",
                        "source": "/admin/develop/tables/get",
                    },
                    {
                        "type": "divider"
                    },
                    {
                        "type": "service",
                        "hiddenOn": "this.model.length==0",
                        "api":  "/admin/develop/curd/columns/$model",
                        "body":   {
                            "type": "combo",
                            "id": "combo_setvalue_item",
                            "name": "fields",
                            "hiddenOn": "this.model.length==0",
                            "label": "新增列",
                            "draggable": true,
                            "mode": "normal",
                            "multiLine": true,
                            "multiple": true,
                            "canAccessSuperData": true,
                            "strictMode": false,
                            "onEvent": {
                                "change": {
                                    "actions": [
                                        {
                                            "actionType": "custom",
                                            "script":(context,doAction,event)=>{
                                                console.log(event);

                                            },

                                        }
                                    ]
                                }
                            },
                            "items": [
                                {
                                    "name": "column_name",
                                    "label": "字段",
                                    "type": "select",
                                    "labelField":"column_name",
                                    "valueField":"column_name",
                                    "source": "${options}",
                                    "onEvent": {
                                        "change": {
                                            "actions": [
                                                {
                                                    "componentId": "combo_setvalue_item",
                                                    "actionType": "setValue",
                                                    "args": {
                                                        "index": "${index}",
                                                        "value": {
                                                            "column_comment": "${ARRAYFIND(event.data.options, item => item.column_name === event.data.column_name).column_comment}",
                                                            "field_type": "${ARRAYFIND(event.data.options, item => item.column_name === event.data.column_name).field_type}",
                                                            "type": "${ARRAYFIND(event.data.options, item => item.column_name === event.data.column_name).type}",
                                                        }
                                                    }
                                                }
                                            ]
                                        }
                                    },

                                },
                                {
                                    "name": "column_comment",
                                    "label": "名称",
                                    "type": "input-text",
                                },
                                {
                                    "name": "field_type",
                                    "label": "属性",
                                    "type": "input-text",
                                },
                                {
                                    "name": "type",
                                    "label": "类型",
                                    "type": "input-text",
                                },
                                {
                                    "type": "input-tag",
                                    "name": "validate",
                                    "label": "验证",
                                    "enableBatchAdd": true,
                                },
                                {
                                    "type": "group",
                                    "body": [
                                        {
                                            "type": "switch",
                                            "name": "required",
                                            "label": "是否必填"
                                        },
                                        {
                                            "type": "switch",
                                            "name": "hidden",
                                            "label": "是否隐藏"
                                        },
                                    ]
                                }
                            ]
                        },
                    },




                ]
            }
        },
        status: 0
    }
    window.jsonpCallback && window.jsonpCallback(response);
})();
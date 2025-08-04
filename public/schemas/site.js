(function () {
    const response = {
        data: {
            "pages": [
                {
                    "label": "Home",
                    "url": "/",
                },
                {
                    "label": "后台管理",
                    "children": [
                        {
                            "label": "用户管理",
                            "redirect": "admin_users",
                            "children": [
                                {
                                    "label": "管理员",
                                    "url": "admin_users",
                                    "schemaApi": "jsonp:/schemas/admin_users.js?callback=jsonpCallback"
                                },
                                {
                                    "label": "角色",
                                    "url": "admin_roles",
                                    "schemaApi": "jsonp:/schemas/admin_roles.js?callback=jsonpCallback"
                                },
                                {
                                    "label": "权限",
                                    "url": "3",
                                    "schema": {
                                        "type": "page",
                                        "title": "页面A-3",
                                        "body": "页面A-3"
                                    }
                                },
                                {
                                    "label": "菜单",
                                    "url": "admin_menus",
                                    "schemaApi": "jsonp:/schemas/admin_menus.js?callback=jsonpCallback"
                                }
                            ]
                        }
                    ]
                },
                {
                    "label": "开发",
                    "redirect": "develop",
                    "children": [

                        {
                            "label": "模型生成",
                            "url": "develop/associations",
                            "schemaApi": "jsonp:/schemas/develop/admin_develop_associations.js?callback=jsonpCallback"
                        },
                        {
                            "label": "curd生成",
                            "url": "develop/curd",
                            "schemaApi": "jsonp:/schemas/develop/admin_develop_curd.js?callback=jsonpCallback"
                        },
                    ]
                }
            ]
        },
        status: 0
    }
    window.jsonpCallback && window.jsonpCallback(response);
})();
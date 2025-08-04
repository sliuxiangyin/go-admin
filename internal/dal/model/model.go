package model

var modelRegistry = map[string]interface{}{
	"admin_roles": AdminRole{},
	"casbin_rule": CasbinRule{},
	"test2": Test2{},
	"admin_menus": AdminMenu{},
	"admin_users": AdminUser{},
	"admin_user_roles": AdminUserRole{},
}
var modelStructTableName = map[string]string{
	"AdminRole": "admin_roles",
	"CasbinRule": "casbin_rule",
	"Test2": "test2",
	"AdminMenu": "admin_menus",
	"AdminUser": "admin_users",
	"AdminUserRole": "admin_user_roles",
}
func GetModel(name string) (interface{}, bool) {
	 v,ok:=modelRegistry[name]
	 return v,ok
}
func GetTableName(name string) (string ,bool) {
	v,ok:= modelStructTableName[name]
	return v,ok
}
func GetStructNameByTableName(tableName string) (string, bool) {
	for k, v := range modelStructTableName {
		if v == tableName {
			return k, true
		}
	}
	return "", false
}

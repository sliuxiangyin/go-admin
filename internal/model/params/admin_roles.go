package params

import "time"

type AdminRolesParam struct {
	Id	int64	`json:"id"  label:"ID"`	// ID
	Name	string	`json:"name"  label:"角色名称"`	// 角色名称
	CreatedAt	time.Time	`json:"created_at"  label:"创建时间"`	// 创建时间
}
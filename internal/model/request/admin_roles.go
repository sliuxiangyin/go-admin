package request

import "time"

type AdminRolesCreateReq struct {
	Id	int64	`json:"id" validate:"" label:"ID"`	// ID
	Name	string	`json:"name" validate:"omitempty,mobile,uniqueDb=admin_users.mobile" label:"角色名称"`	// 角色名称
	CreatedAt	time.Time	`json:"created_at" validate:"" label:"创建时间"`	// 创建时间
}
 type AdminRolesUpdateReq struct {
	Id	int64	`json:"id" validate:"" label:"ID"`	// ID
	Name	string	`json:"name" validate:"omitempty,mobile,uniqueDb=admin_users.mobile" label:"角色名称"`	// 角色名称
	CreatedAt	time.Time	`json:"created_at" validate:"" label:"创建时间"`	// 创建时间
}
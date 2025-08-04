package request

import "time"

type AdminMenusCreateReq struct {
	Id        int64     `json:"id" validate:"" label:""`                 //
	ParentId  int64     `json:"parent_id" validate:"" label:"父菜单ID"`     // 父菜单ID
	Name      string    `json:"name" validate:"" label:"菜单名称"`           // 菜单名称
	Type      int64     `json:"type" validate:"" label:"类型 0目录 1菜单 2按钮"` // 类型 0目录 1菜单 2按钮
	Path      string    `json:"path" validate:"" label:"前端路由路径"`         // 前端路由路径
	Component string    `json:"component" validate:"" label:"组件路径"`      // 组件路径
	Redirect  string    `json:"redirect" validate:"" label:"重定向路径"`      // 重定向路径
	RouteName string    `json:"route_name" validate:"" label:"路由name"`   // 路由name
	Icon      string    `json:"icon" validate:"" label:"图标"`             // 图标
	OrderNum  int64     `json:"order_num" validate:"" label:"排序"`        // 排序
	Visible   bool      `json:"visible" validate:"" label:"是否显示"`        // 是否显示
	ApiUrl    string    `json:"api_url" validate:"" label:"后端API地址"`     // 后端API地址
	Method    string    `json:"method" validate:"" label:"API方法"`        // API方法
	Status    bool      `json:"status" validate:"" label:"状态"`           // 状态
	CreatedAt time.Time `json:"created_at" validate:"" label:"创建时间"`     // 创建时间
	UpdatedAt time.Time `json:"updated_at" validate:"" label:"更新时间"`     // 更新时间
}
type AdminMenusUpdateReq struct {
	Id        int64     `json:"id" validate:"" label:""`                 //
	ParentId  int64     `json:"parent_id" validate:"" label:"父菜单ID"`     // 父菜单ID
	Name      string    `json:"name" validate:"" label:"菜单名称"`           // 菜单名称
	Type      int64     `json:"type" validate:"" label:"类型 0目录 1菜单 2按钮"` // 类型 0目录 1菜单 2按钮
	Path      string    `json:"path" validate:"" label:"前端路由路径"`         // 前端路由路径
	Component string    `json:"component" validate:"" label:"组件路径"`      // 组件路径
	Redirect  string    `json:"redirect" validate:"" label:"重定向路径"`      // 重定向路径
	RouteName string    `json:"route_name" validate:"" label:"路由name"`   // 路由name
	Icon      string    `json:"icon" validate:"" label:"图标"`             // 图标
	OrderNum  int64     `json:"order_num" validate:"" label:"排序"`        // 排序
	Visible   bool      `json:"visible" validate:"" label:"是否显示"`        // 是否显示
	ApiUrl    string    `json:"api_url" validate:"" label:"后端API地址"`     // 后端API地址
	Method    string    `json:"method" validate:"" label:"API方法"`        // API方法
	Status    bool      `json:"status" validate:"" label:"状态"`           // 状态
	CreatedAt time.Time `json:"created_at" validate:"" label:"创建时间"`     // 创建时间
	UpdatedAt time.Time `json:"updated_at" validate:"" label:"更新时间"`     // 更新时间
}

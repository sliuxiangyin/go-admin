package params

import "time"

type AdminMenusParam struct {
	Id        int64     `json:"id"  label:""`                 //
	ParentId  int64     `json:"parent_id"  label:"父菜单ID"`     // 父菜单ID
	Name      string    `json:"name"  label:"菜单名称"`           // 菜单名称
	Type      int64     `json:"type"  label:"类型 0目录 1菜单 2按钮"` // 类型 0目录 1菜单 2按钮
	Path      string    `json:"path"  label:"前端路由路径"`         // 前端路由路径
	Component string    `json:"component"  label:"组件路径"`      // 组件路径
	Redirect  string    `json:"redirect"  label:"重定向路径"`      // 重定向路径
	RouteName string    `json:"route_name"  label:"路由name"`   // 路由name
	Icon      string    `json:"icon"  label:"图标"`             // 图标
	OrderNum  int64     `json:"order_num"  label:"排序"`        // 排序
	Visible   bool      `json:"visible"  label:"是否显示"`        // 是否显示
	ApiUrl    string    `json:"api_url"  label:"后端API地址"`     // 后端API地址
	Method    string    `json:"method"  label:"API方法"`        // API方法
	Status    bool      `json:"status"  label:"状态"`           // 状态
	CreatedAt time.Time `json:"created_at"  label:"创建时间"`     // 创建时间
	UpdatedAt time.Time `json:"updated_at"  label:"更新时间"`     // 更新时间
}

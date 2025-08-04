package request

type AdminUserCreateReq struct {
	Username string  `json:"username" validate:"required,min=4,max=20,uniqueDb=admin_users.username" label:"账号"`
	Password string  `json:"password" validate:"required,min=4,max=20" label:"密码"`
	Email    string  `json:"email"  validate:"omitempty,email,uniqueDb=admin_users.email"  label:"邮箱" `
	Phone    string  `json:"phone"  validate:"omitempty,mobile,uniqueDb=admin_users.mobile"  label:"手机号"`
	Avatar   string  `json:"avatar" validate:"omitempty,filepath"`
	Status   bool    `json:"status"  label:"状态"`
	Roles    []int64 `json:"roles"  label:"状态"`
}
type AdminUserUpdateReq struct {
	Username string  `json:"username" validate:"required,min=4,max=20,uniqueDb=admin_users.username;id!=$ID" label:"账号"`
	Password string  `json:"password" validate:"omitempty,min=4,max=20" label:"密码"`
	Email    string  `json:"email"  validate:"omitempty,email,uniqueDb=admin_users.email;id!=$ID"   label:"邮箱"`
	Phone    string  `json:"phone"  validate:"omitempty,mobile,uniqueDb=admin_users.phone;id!=$ID"    label:"手机号"`
	Avatar   string  `json:"avatar" validate:"omitempty,filepath"`
	Status   bool    `json:"status"  label:"状态"`
	Roles    []int64 `json:"roles"  label:"状态"`
}

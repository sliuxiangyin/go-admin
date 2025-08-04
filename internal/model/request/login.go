package request

type Login struct {
	UserName string `json:"username"  form:"username" validate:"required,min=4,max=20" label:"用户名"`
	PassWord string `json:"password"  form:"password" validate:"required,min=5,max=50" label:"密码"`
}

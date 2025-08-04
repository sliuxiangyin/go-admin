package validate

import (
	"go-vite-tailwind-admin/internal/infra/config"
	"go-vite-tailwind-admin/internal/infra/database"
	"go-vite-tailwind-admin/internal/model/request"
	"testing"
)

func TestName(t *testing.T) {
	conf := config.Init("D:\\code\\go-vite-tailwind-admin\\dev_config.toml")
	db := database.Init(conf.Database)

	va := Init(db)

	err := va.Struct(request.AdminUserUpdateReq{
		ID:       4,
		Username: "test2",
		Password: "123456",
		Email:    "",
		Phone:    "13980073024",
		Avatar:   "",
		Status:   0,
	})
	println(err.Error())
}

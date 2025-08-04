package curd

import (
	"fmt"
	"github.com/duke-git/lancet/v2/strutil"
	"go-vite-tailwind-admin/internal/dal/model"
	"go-vite-tailwind-admin/internal/infra/config"
	"go-vite-tailwind-admin/internal/infra/database"
	model2 "go-vite-tailwind-admin/internal/vender/develop/curd/model"
	"testing"
)

func TestGetColumns(t *testing.T) {
	conf := config.Init()
	db := database.Init(conf.Database)
	service := new(CurdService)
	_, err := service.GetColumns(db, "admin_users")
	if err != nil {
		return
	}
}

func TestStrutil(t *testing.T) {
	name := "admin_users"

	fmt.Println(strutil.UpperFirst(strutil.CamelCase(name)))
	//AdminUsers

	fmt.Println(strutil.CamelCase(name))
	//admin_users
}

func TestGenerateTempl(t *testing.T) {
	curdTemplate := new(CurdTemplate)
	name, _ := model.GetStructNameByTableName("admin_roles")
	err := curdTemplate.Generate(model2.GenerateConf{
		PageName:    "admin_roles",
		ModelName:   name,
		ParamsOut:   "D:\\code\\go-vite-tailwind-admin\\internal\\model\\params",
		RequestOut:  "D:\\code\\go-vite-tailwind-admin\\internal\\model\\request",
		PageTmpl:    "D:\\code\\go-vite-tailwind-admin\\cmd\\gen_handler\\templates\\page.tmpl",
		HandlerTmpl: "D:\\code\\go-vite-tailwind-admin\\cmd\\gen_handler\\templates\\handler.tmpl",
		ServiceTmpl: "D:\\code\\go-vite-tailwind-admin\\cmd\\gen_handler\\templates\\service.tmpl",
		HandlerOut:  "D:\\code\\go-vite-tailwind-admin\\internal\\handlers",
		ServiceOut:  "D:\\code\\go-vite-tailwind-admin\\internal\\services",
		PageOut:     "D:\\code\\go-vite-tailwind-admin\\public\\schemas",
		RoutePath:   "D:\\code\\go-vite-tailwind-admin\\internal\\routes\\admin.go",
		IsForce:     true,
		Fields: []model2.CurdFieldsParams{
			{ColumnComment: "ID", Type: "int64", ColumnName: "id"},
			{ColumnComment: "角色名称", Type: "string", ColumnName: "name", Validates: "omitempty,mobile,uniqueDb=admin_users.mobile"},
			{ColumnComment: "创建时间", Type: "time.Time", ColumnName: "created_at"},
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
}

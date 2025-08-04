package main

import (
	"go-vite-tailwind-admin/internal/infra/config"
	"go-vite-tailwind-admin/internal/infra/database"
	"gorm.io/gen"
	"gorm.io/gorm"
)

type Querier interface {
}

func main() {
	conf := config.Init()
	db := database.Init(conf.Database)

	g := gen.NewGenerator(gen.Config{
		OutPath: "../../internal/dal/query",
		Mode:    gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface,
	})
	//| gen.WithQueryInterface
	g.UseDB(db) // 传入已初始化的*gorm.DB实例
	dataMap := map[string]func(columnType gorm.ColumnType) (dataType string){
		"tinyint":   func(columnType gorm.ColumnType) (dataType string) { return "int64" },
		"smallint":  func(columnType gorm.ColumnType) (dataType string) { return "int64" },
		"mediumint": func(columnType gorm.ColumnType) (dataType string) { return "int64" },
		"int":       func(columnType gorm.ColumnType) (dataType string) { return "int64" },
	}
	g.WithDataTypeMap(dataMap)
	// 自动生成全部表

	//	Roles []AdminRole  `gorm:"many2many:admin_user_roles;joinForeignKey:UserID;JoinReferences:RoleID"`
	//roles := g.GenerateModel("admin_roles")

	//g.ApplyBasic(g.GenerateAllTable()...)
	//var opts = make([]gen.ModelOpt, 0)
	//opts = append(opts, gen.FieldRelate(field.HasOne, "Roles", roles, &field.RelateConfig{
	//	GORMTag: field.GormTag{
	//		"foreignKey": []string{"ID"},
	//		"references": []string{"RoleID"}},
	//}))
	//
	//g.ApplyBasic(g.GenerateModel("admin_user_roles", opts...,
	//))
	g.ApplyBasic(g.GenerateAllTable()...)
	g.ApplyInterface(func(Querier) {}, g.GenerateAllTable()...)
	// 执行生成
	g.Execute()
}

package curd

import (
	"errors"
	"fmt"
	"github.com/duke-git/lancet/v2/strutil"
	"go-vite-tailwind-admin/internal/dal/model"
	model2 "go-vite-tailwind-admin/internal/vender/develop/curd/model"
	"go-vite-tailwind-admin/internal/vender/develop/infra"
	"gorm.io/gen"
	"gorm.io/gorm"
	"reflect"
	"strings"
)

type CurdService struct {
}

func NewCurdService() *CurdService {
	return &CurdService{}
}

func (ser *CurdService) GetColumns(db *gorm.DB, name string) ([]model2.FieldColumn, error) {
	var fields = make([]model2.FieldColumn, 0)

	generator := infra.GetNewGenerator(db)

	generateModel := generator.GenerateModel(name)

	for _, field := range generateModel.Fields {
		fields = append(fields, model2.FieldColumn{
			Name:          field.Name,
			Type:          field.Type,
			ColumnName:    field.ColumnName,
			ColumnComment: field.ColumnComment,
			FieldType:     "key",
		})
	}
	getModel, ok := model.GetModel(name)
	if !ok {
		return []model2.FieldColumn{}, errors.New("model not found")
	}
	t := reflect.TypeOf(getModel)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		fieldType := field.Type

		gormTag := field.Tag.Get("gorm")

		if !strings.Contains(gormTag, "column:") {
			if fieldType.Kind() == reflect.Slice {
				elemType := fieldType.Elem()
				// 输出类型名
				//println(fmt.Println("字段类型：", fieldType.String())) // 输出: []main.AdminRole
				//fmt.Println("元素类型名：", elemType.Name())            // 输出: AdminRole
				//fmt.Println("元素完整类型：", elemType.String())         // 输出: main.AdminRole
				//fmt.Println("元素包路径：", elemType.PkgPath())         // 输出: 包路径，如 main

				tableName, ok := model.GetTableName(elemType.Name())
				if !ok {
					continue
				}
				fields = append(fields, model2.FieldColumn{
					Name:          field.Name,
					Type:          elemType.Name(),
					ColumnName:    strutil.SnakeCase(elemType.Name()),
					ColumnComment: "",
					FieldType:     "array",
					ChildColumns: buildFieldColumn(generator, tableName, func(columnName string) string {
						return columnName
					}, "object"),
				})
			}

			if fieldType.Kind() == reflect.Struct {
				tableName, ok := model.GetTableName(fieldType.Name())
				if !ok {
					continue
				}
				fields = append(fields, buildFieldColumn(generator, tableName, func(columnName string) string {
					return fmt.Sprintf("%s.%s", strutil.SnakeCase(fieldType.Name()), columnName)
				}, "object")...)

			}
		}

	}
	return fields, nil
}

type FieldColumnCallback func(columnName string) string

func buildFieldColumn(generator *gen.Generator, tableName string, callback FieldColumnCallback, fieldType string) []model2.FieldColumn {
	generateModel2 := generator.GenerateModel(tableName)

	var fields = make([]model2.FieldColumn, 0)
	for _, field2 := range generateModel2.Fields {
		fields = append(fields, model2.FieldColumn{
			Name: field2.Name,
			Type: field2.Type,
			//ColumnName:    fmt.Sprintf("%s.%s", strutil.SnakeCase(fieldType.Name()), field2.ColumnName),
			ColumnName:    callback(field2.ColumnName),
			ColumnComment: field2.ColumnComment,
			FieldType:     fieldType,
		})
	}
	return fields
}

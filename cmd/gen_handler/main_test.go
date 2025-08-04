package main

import (
	"go-vite-tailwind-admin/internal/dal/model"
	"reflect"
	"testing"
)

func TestName(t *testing.T) {

	println(SnakeToCamel("admin_users"))

}

func TestGetModelFields(t *testing.T) {
	user := model.AdminUser{}

	typeOf := reflect.TypeOf(user)
	if typeOf.Kind() == reflect.Ptr {
		typeOf = typeOf.Elem()
	}
	for i := 0; i < typeOf.NumField(); i++ {
		name := typeOf.Field(i).Name
		if name != "" {
			println(name)
		}
		dbTag := typeOf.Field(i).Tag.Get("json") // 或 "gorm"
		if dbTag != "" {
			println(dbTag)
		}
	}
}

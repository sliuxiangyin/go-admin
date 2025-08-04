package validate

import (
	"fmt"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	"reflect"
	"strings"
)

type UniqueDbValidate struct {
	base *BaseValidate
}

func NewUniqueDbValidate(base *BaseValidate) *UniqueDbValidate {
	return &UniqueDbValidate{
		base: base,
	}
}

func (u *UniqueDbValidate) register() {
	err := u.base.validate.RegisterValidation("uniqueDb", u.uniqueValidator)
	if err != nil {
		panic(err)
	}
	// 注册翻译器
	_ = u.base.validate.RegisterTranslation("uniqueDb", trans, func(ut ut.Translator) error {
		return ut.Add("uniqueDb", "{0}已存在 ", true)
	}, func(ut ut.Translator, fe validator.FieldError) string {
		t, _ := ut.T("uniqueDb", fe.Field())
		return t
	})
}

/*
*
| 用法示例                                    | 说明              |
| --------------------------------------- | --------------- |
| `unique=users.email`                    | 基础唯一验证          |
| `unique=users.username+email`           | 多字段组合唯一验证       |
| `unique=users.email;id=$ID`             | 更新场景下排除当前记录     |
| `unique=users.email;id!=2`              | 排除某条固定记录        |
| `unique=users.email;name=$Name`         | 支持条件字段值来自结构体字段  |
| `unique=users.email;id!=$ID name=$Name` | 多条件 + 支持结构体动态字段 |
*/
func (u *UniqueDbValidate) uniqueValidator(fl validator.FieldLevel) bool {
	param := fl.Param()
	if param == "" {
		return false
	}

	parent := fl.Parent()
	paramParts := strings.Split(param, ";")
	if len(paramParts) < 1 {
		return false
	}

	// --- 解析唯一验证字段（第一个部分）
	tfParts := strings.SplitN(paramParts[0], ".", 2)
	if len(tfParts) != 2 {
		return false
	}
	tableName := tfParts[0]
	fields := strings.Split(tfParts[1], "+")

	stmt := u.base.db.Table(tableName)
	for _, field := range fields {
		field = strings.TrimSpace(field)
		val := u.getFieldValueByName(parent, field)
		if val == nil {
			return false
		}
		stmt = stmt.Where(fmt.Sprintf("%s = ?", field), val)
	}

	// --- 解析附加条件（从 paramParts[1:] 开始）
	for _, condition := range paramParts[1:] {
		if condition == "" {
			continue
		}
		var field, op, value string
		if strings.Contains(condition, "!=") {
			parts := strings.SplitN(condition, "!=", 2)
			field, op = strings.TrimSpace(parts[0]), "!="
			value = strings.TrimSpace(parts[1])
		} else if strings.Contains(condition, "=") {
			parts := strings.SplitN(condition, "=", 2)
			field, op = strings.TrimSpace(parts[0]), "="
			value = strings.TrimSpace(parts[1])
		} else {
			continue
		}

		// 支持结构体字段引用，例如 $ID、$Name
		if strings.HasPrefix(value, "$") {
			structField := value[1:]
			v := u.getFieldValueByName(parent, structField)
			if v == nil {
				return false
			}
			value = fmt.Sprint(v)
		}

		if op == "=" {
			stmt = stmt.Where(fmt.Sprintf("%s = ?", field), value)
		} else if op == "!=" {
			stmt = stmt.Where(fmt.Sprintf("%s <> ?", field), value)
		}
	}

	// --- 查询验证
	var count int64
	if err := stmt.Count(&count).Error; err != nil {
		return false
	}

	return count == 0
}

func (u *UniqueDbValidate) getFieldValueByName(sv reflect.Value, name string) interface{} {
	if sv.Kind() == reflect.Ptr {
		sv = sv.Elem()
	}
	field := sv.FieldByNameFunc(func(fieldName string) bool {
		return strings.EqualFold(fieldName, name)
	})
	if !field.IsValid() {
		return nil
	}
	return field.Interface()
}
